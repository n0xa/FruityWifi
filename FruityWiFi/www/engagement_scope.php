<?php
/*
    CZAnanas engagement scope (docs/DESIGN-czananas.md §5.2, issue #11).

    The single, fail-closed allow/deny policy every offensive module consults
    before it fires. One source of truth; each module translates it into its own
    native filter via the scope_to_* helpers, or refuses to run if it cannot.

    TWO AXES:
      - mode (WHICH):  whitelist = only the listed MAC/SSID may be touched;
                       blacklist = anyone EXCEPT the listed may be touched.
      - allow_broadcast (HOW): broadcast-destination techniques (whole-AP deauth,
                       loud-mana beacons, beacon floods) are refused unless the
                       operator has explicitly enabled them. Scope still limits
                       WHICH AP a broadcast may be aimed at (an AP-scoped deauth is
                       spoofed from the target AP, on its channel, to its own
                       associated stations -- it cannot reach a bystander network);
                       this flag only permits the broadcast technique at all. An
                       *untargeted* sweep (amok with no AP target) has nothing for
                       the scope to constrain, so it needs allow_broadcast AND is
                       refused under whitelist.

    Factory default is mode "" (undefined) -> fail-closed: nothing offensive runs
    until the operator defines a scope in the first-run setup (web setup flow /
    LCD pre-menu gate).

    This file is pure library (no output, no side effects on include).
*/

// Include guard: callers use plain include (not include_once), and a request can
// pull this in twice (the first-run gate require_once's it; a module's action
// chain then plain-includes it). A `return` guard does NOT help -- top-level
// functions are early-bound at compile time, before it runs -- so wrap the whole
// library in function_exists(): conditional declarations are late-bound and a
// re-include simply skips them.
if (!function_exists('scope_norm_mac')) {

if (!defined('FW_SCOPE_FILE')) {
    define('FW_SCOPE_FILE', '/usr/share/fruitywifi/conf/engagement-scope.json');
}

// Normalize a MAC to lowercase aa:bb:cc:dd:ee:ff, or "" if not a valid MAC.
function scope_norm_mac($m) {
    $m = strtolower(trim((string) $m));
    $m = str_replace('-', ':', $m);
    return preg_match('/^([0-9a-f]{2}:){5}[0-9a-f]{2}$/', $m) ? $m : "";
}

// Load and validate the scope object. Unknown/invalid -> mode "" (fail-closed).
function scope_load() {
    $def = array("mode" => "", "clients" => array(), "ssids" => array(), "allow_broadcast" => false);
    if (!is_readable(FW_SCOPE_FILE)) {
        return $def;
    }
    $j = json_decode(@file_get_contents(FW_SCOPE_FILE), true);
    if (!is_array($j)) {
        return $def;
    }
    $mode = (isset($j["mode"]) && in_array($j["mode"], array("whitelist", "blacklist"), true))
          ? $j["mode"] : "";
    $clients = array();
    foreach ((array)($j["clients"] ?? array()) as $c) {
        $n = scope_norm_mac($c);
        if ($n !== "") { $clients[] = $n; }
    }
    $ssids = array();
    foreach ((array)($j["ssids"] ?? array()) as $s) {
        $s = trim((string) $s);
        if ($s !== "") { $ssids[] = $s; }
    }
    return array(
        "mode"            => $mode,
        "clients"         => array_values(array_unique($clients)),
        "ssids"           => array_values(array_unique($ssids)),
        "allow_broadcast" => !empty($j["allow_broadcast"]),
    );
}

// Persist a scope object. Returns true on success.
function scope_save($mode, array $clients, array $ssids, $allow_broadcast = false) {
    $mode = in_array($mode, array("whitelist", "blacklist"), true) ? $mode : "";
    $c = array();
    foreach ($clients as $x) { $n = scope_norm_mac($x); if ($n !== "") { $c[] = $n; } }
    $s = array();
    foreach ($ssids as $x) { $x = trim((string) $x); if ($x !== "") { $s[] = $x; } }
    $obj = array(
        "mode"            => $mode,
        "clients"         => array_values(array_unique($c)),
        "ssids"           => array_values(array_unique($s)),
        "allow_broadcast" => (bool) $allow_broadcast,
    );
    return (@file_put_contents(FW_SCOPE_FILE, json_encode($obj, JSON_PRETTY_PRINT) . "\n") !== false);
}

// A scope is "configured" only when a mode is set -- there is no implicit
// "attack everything". Factory ships unconfigured; first-run setup forces this.
function scope_is_configured($s = null) {
    $s = ($s === null) ? scope_load() : $s;
    return $s["mode"] !== "";
}

// Has the operator explicitly enabled broadcast-destination techniques?
function scope_allows_broadcast($s = null) {
    $s = ($s === null) ? scope_load() : $s;
    return !empty($s["allow_broadcast"]);
}

/*
 * Can a tool run a given kind of action under the active scope?
 *   $attack_kind:
 *     "passive"    -- listening/recon; always allowed.
 *     "targeted"   -- aimed at a specific MAC/SSID; allowed once a scope is set
 *                     (the scope_to_* translator enforces WHICH).
 *     "broadcast"  -- broadcast-destination frame aimed at a scoped AP/clients
 *                     (whole-AP deauth, loud beacons); allowed only if a scope is
 *                     set AND allow_broadcast is on. Scope still bounds the AP.
 *     "untargeted" -- a sweep with no AP target (amok); needs allow_broadcast and
 *                     is refused under whitelist (nothing listed to act within).
 * Fail-closed: no scope at all -> no (except passive).
 */
function scope_can_run($s, $attack_kind, &$why = null) {
    if ($attack_kind === "passive") {
        return true;
    }
    if (!scope_is_configured($s)) {
        $why = "No engagement scope is set. Choose whitelist or blacklist in setup first.";
        return false;
    }
    if ($attack_kind === "broadcast" || $attack_kind === "untargeted") {
        if (empty($s["allow_broadcast"])) {
            $why = "Broadcast actions are disabled in this engagement scope. Enable 'allow broadcast' to permit whole-AP deauth / loud beacons.";
            return false;
        }
        if ($attack_kind === "untargeted" && $s["mode"] === "whitelist") {
            $why = "An untargeted sweep has no scoped AP to aim at under whitelist. Name the target, or use blacklist.";
            return false;
        }
    }
    return true;
}

/*
 * Translate the client-MAC scope into hostapd ACL config and write the MAC
 * list file. Returns the config lines to append to a hostapd(-mana) .conf:
 *   whitelist -> macaddr_acl=1 + accept_mac_file (deny unless listed)
 *   blacklist -> macaddr_acl=0 + deny_mac_file   (accept unless listed)
 * (This is the association ACL -- a targeted filter. The mana module separately
 *  gates its *loud* broadcast behaviour through scope_can_run($s,"broadcast").)
 */
function scope_to_hostapd_acl($s, $mac_file) {
    @file_put_contents($mac_file, implode("\n", $s["clients"]) . "\n");
    if ($s["mode"] === "whitelist") {
        return "macaddr_acl=1\naccept_mac_file=$mac_file\n";
    }
    return "macaddr_acl=0\ndeny_mac_file=$mac_file\n";
}

// Does the scope protect (blacklist) or exclude-from (whitelist) a given SSID?
function scope_has_ssid($s, $ssid) {
    return in_array(trim((string) $ssid), $s["ssids"], true);
}

/*
 * Translate the scope into mdk3 flags for a given attack mode letter.
 * Returns true and sets $opt (flags to append) on success; false + $why on refuse.
 *
 * WARNING: mdk3's flags are INVERTED relative to our terms --
 *   mdk3 -b <file> = "run test ON these"   = our WHITELIST (attack only these)
 *   mdk3 -w <file> = "do NOT touch these"  = our BLACKLIST (spare these)
 */
function scope_to_mdk3($s, $mode, $mac_file, $ssid_file, &$opt, &$why) {
    $opt = "";
    if (!scope_is_configured($s)) {
        $why = "No engagement scope is set.";
        return false;
    }

    if ($mode === "d") {   // deauth -- a broadcast-destination technique
        $haveTargets = !empty($s["clients"]);
        // Targets listed -> AP/clients-scoped broadcast; none -> untargeted amok.
        $kind = $haveTargets ? "broadcast" : "untargeted";
        if (!scope_can_run($s, $kind, $why)) {
            return false;
        }
        @file_put_contents($mac_file, implode("\n", $s["clients"]) . "\n");
        if ($s["mode"] === "whitelist") {
            // untargeted is already refused above, so targets exist here.
            $opt = " -b " . $mac_file;   // attack ONLY the scoped clients/APs
        } else {
            // blacklist: spare the listed; empty list + allow_broadcast = full amok.
            if ($haveTargets) { $opt = " -w " . $mac_file; }
        }
        return true;
    }

    if ($mode === "b") {   // beacon flood -- broadcast frames, SSID-scopable
        if (!scope_can_run($s, "broadcast", $why)) {
            return false;
        }
        if ($s["mode"] === "blacklist") {
            $why = "Beacon flood invents SSIDs, so a blacklist can't constrain it; use whitelist with scoped SSIDs.";
            return false;
        }
        if (empty($s["ssids"])) {
            $why = "Beacon flood under whitelist needs scoped SSIDs to flood.";
            return false;
        }
        @file_put_contents($ssid_file, implode("\n", $s["ssids"]) . "\n");
        $opt = " -f " . $ssid_file;      // flood ONLY the scoped SSIDs
        return true;
    }

    // auth DoS ('a') and anything else target an AP, not a client/SSID -- the
    // current scope object can't constrain them, so refuse rather than pretend.
    $why = "mdk3 '" . $mode . "' mode can't be constrained to the engagement scope (no AP/BSSID dimension).";
    return false;
}

/*
 * Translate the scope into bettercap arp.spoof caplet lines (SSID dimension
 * doesn't apply -- bettercap works at L2/L3 on an existing network). Returns
 * true and fills $lines on success; false + $why on refuse. ARP spoofing is
 * per-host (excludable), so it is never a "broadcast" refuse.
 *   whitelist -> set arp.spoof.targets <clients>   (spoof only these)
 *   blacklist -> set arp.spoof.whitelist <clients> (spoof the subnet, spare these)
 */
function scope_to_bettercap($s, &$lines, &$why) {
    $lines = array();
    if (!scope_is_configured($s)) {
        $why = "No engagement scope is set.";
        return false;
    }
    if ($s["mode"] === "whitelist") {
        if (empty($s["clients"])) { $why = "Whitelist has no client MACs for bettercap arp.spoof to target."; return false; }
        $lines[] = "set arp.spoof.targets " . implode(",", $s["clients"]);
    } else {
        // blacklist: targets defaults to the whole subnet; spare the protected.
        if (!empty($s["clients"])) {
            $lines[] = "set arp.spoof.whitelist " . implode(",", $s["clients"]);
        }
    }
    return true;
}

} // end function_exists guard
?>

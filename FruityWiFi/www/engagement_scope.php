<?php
/*
    CZAnanas engagement scope (docs/DESIGN-czananas.md §5.2, issue #11).

    The single, fail-closed allow/deny policy every offensive module consults
    before it fires. One source of truth; each module translates it into its own
    native filter via the scope_to_* helpers, or refuses to run if it cannot.

    This file is pure library (no output, no side effects on include).
*/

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
    $def = array("mode" => "", "clients" => array(), "ssids" => array());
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
        "mode"    => $mode,
        "clients" => array_values(array_unique($clients)),
        "ssids"   => array_values(array_unique($ssids)),
    );
}

// Persist a scope object. Returns true on success.
function scope_save($mode, array $clients, array $ssids) {
    $mode = in_array($mode, array("whitelist", "blacklist"), true) ? $mode : "";
    $c = array();
    foreach ($clients as $x) { $n = scope_norm_mac($x); if ($n !== "") { $c[] = $n; } }
    $s = array();
    foreach ($ssids as $x) { $x = trim((string) $x); if ($x !== "") { $s[] = $x; } }
    $obj = array(
        "mode"    => $mode,
        "clients" => array_values(array_unique($c)),
        "ssids"   => array_values(array_unique($s)),
    );
    return (@file_put_contents(FW_SCOPE_FILE, json_encode($obj, JSON_PRETTY_PRINT) . "\n") !== false);
}

// A scope is "configured" only when a mode is set -- there is no implicit
// "attack everything".
function scope_is_configured($s = null) {
    $s = ($s === null) ? scope_load() : $s;
    return $s["mode"] !== "";
}

/*
 * Can a tool run a given kind of attack under the active scope?
 *   $attack_kind: "targeted" | "broadcast" | "ap" | "passive"
 * Fail-closed: no scope at all -> no. And blacklist forbids broadcast (you
 * cannot exclude a protected device from a frame addressed to everyone).
 */
function scope_can_run($s, $attack_kind, &$why = null) {
    if (!scope_is_configured($s)) {
        $why = "No engagement scope is set. Choose whitelist or blacklist on the Scope page first.";
        return false;
    }
    if ($attack_kind === "broadcast" && $s["mode"] === "blacklist") {
        $why = "Blacklist mode forbids broadcast attacks -- a broadcast frame can't spare the protected devices. Use a targeted mode.";
        return false;
    }
    return true;
}

/*
 * Translate the client-MAC scope into hostapd ACL config and write the MAC
 * list file. Returns the config lines to append to a hostapd(-mana) .conf:
 *   whitelist -> macaddr_acl=1 + accept_mac_file (deny unless listed)
 *   blacklist -> macaddr_acl=0 + deny_mac_file   (accept unless listed)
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

    if ($mode === "d") {   // deauth amok -- targetable, so it honours either mode
        @file_put_contents($mac_file, implode("\n", $s["clients"]) . "\n");
        if ($s["mode"] === "whitelist") {
            if (empty($s["clients"])) { $why = "Whitelist has no client MACs for mdk3 deauth to target."; return false; }
            $opt = " -b " . $mac_file;   // attack ONLY the scoped clients
        } else {
            $opt = " -w " . $mac_file;   // blacklist: attack all EXCEPT the protected
        }
        return true;
    }

    if ($mode === "b") {   // beacon flood -- broadcast frames, but SSID-scopable
        if ($s["mode"] === "blacklist") {
            $why = "Beacon flood is a broadcast; blacklist can't spare a protected SSID.";
            return false;
        }
        if (empty($s["ssids"])) { $why = "Beacon flood under whitelist needs scoped SSIDs to flood."; return false; }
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
?>

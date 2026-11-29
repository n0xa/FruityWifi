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
?>

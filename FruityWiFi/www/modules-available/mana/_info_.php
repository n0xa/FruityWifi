<?php
$mod_name="mana";
$mod_version="2.0";
$mod_path="/usr/share/fruitywifi/www/modules/$mod_name";
$mod_logs="$log_path/$mod_name.log";
$mod_logs_history="$mod_path/includes/logs/";
$mod_logs_panel="enabled";
$mod_panel="show";
$mod_type="service";
$mod_isup="pgrep -x hostapd-mana | head -1";
$mod_alias="Mana";
$mod_dep="Responder";
$mod_responderisup="ps auxww | grep -iEe 'responder' | grep -v -e grep";

# OPTIONS (hostapd-mana 2.x)
# Saved via the api module's config endpoint, which rewrites the vars below.
$mod_mana_iface="wlan1";       // ATTACK radio -- keep this OFF the management iface
$mod_mana_ssid="Free WiFi";    // evil-AP SSID
$mod_mana_channel="6";
$mod_mana_loud="1";            // mana_loud: respond to probes for SSIDs we aren't
                              // beaconing (the "karma" lure behaviour)
$mod_mana_eapsuccess="0";      // accept any EAP identity (enterprise cred capture)

# EXEC
$bin_hostapd_mana = "/usr/sbin/hostapd-mana";
$bin_hostapd_mana_cli = "/usr/sbin/hostapd-mana_cli";
$mana_conf = "$mod_path/includes/hostapd-mana.conf";
$mana_ctrl = "/var/run/hostapd-mana";
$bin_nmcli = "/usr/bin/nmcli";
$bin_echo = "/bin/echo";
$bin_cp = "/bin/cp";
$bin_rm = "/bin/rm";
?>

<?php
/*
    Copyright (C) 2013-2016 xtr4nge [_AT_] gmail.com

    This program is free software: you can redistribute it and/or modify
    it under the terms of the GNU General Public License as published by
    the Free Software Foundation, either version 3 of the License, or
    (at your option) any later version.

    This program is distributed in the hope that it will be useful,
    but WITHOUT ANY WARRANTY; without even the implied warranty of
    MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
    GNU General Public License for more details.

    You should have received a copy of the GNU General Public License
    along with this program.  If not, see <http://www.gnu.org/licenses/>.
*/
?>
<?php
include "../../../login_check.php";
include "../../../config/config.php";
include "../_info_.php";
include "../../../functions.php";

// Checking POST & GET variables...
if ($regex == 1) {
    regex_standard($_GET["service"] ?? "", "../msg.php", $regex_extra);
    regex_standard($_GET["action"] ?? "", "../msg.php", $regex_extra);
    regex_standard($_GET["page"] ?? "", "../msg.php", $regex_extra);
    regex_standard($_GET["install"] ?? "", "../msg.php", $regex_extra);
}

$service = $_GET['service'] ?? "";
$action = $_GET['action'] ?? "";
$page = $_GET['page'] ?? "";
$install = $_GET['install'] ?? "";

/*
 * hostapd-mana 2.x rewrite.
 *
 * The old module toggled mana_enable/mana_disable on a mana-patched hostapd that
 * the core was supposed to be running -- it never was, so it could not work. This
 * version is self-contained: it brings up hostapd-mana on its own ATTACK radio
 * ($mod_mana_iface, default wlan1), which must be a *different* radio from the one
 * carrying the management link (see the radio-roles section of
 * docs/DESIGN-czananas.md). mana's runtime toggles are then available via
 * hostapd-mana_cli on the control socket.
 */

$iface = $mod_mana_iface;

if ($service != "") {

    if ($action == "start") {

        // archive the previous log
        if (is_file($mod_logs) && filesize($mod_logs) > 0) {
            $exec = "$bin_cp $mod_logs $mod_logs_history".gmdate("Ymd-H-i-s").".log";
            exec_fruitywifi($exec);
            $exec = "$bin_echo '' > $mod_logs";
            exec_fruitywifi($exec);
        }

        // Generate the hostapd-mana config from the saved options.
        $conf  = "interface=$iface\n";
        $conf .= "driver=nl80211\n";
        $conf .= "ssid=$mod_mana_ssid\n";
        $conf .= "channel=$mod_mana_channel\n";
        $conf .= "hw_mode=g\n";
        $conf .= "ctrl_interface=$mana_ctrl\n";
        $conf .= "enable_mana=1\n";
        $conf .= "mana_loud=".($mod_mana_loud == "1" ? "1" : "0")."\n";
        $conf .= "mana_macacl=0\n";
        if ($mod_mana_eapsuccess == "1") {
            $conf .= "mana_wpe=1\n";
            $conf .= "mana_eap_success_page=1\n";
        }
        @file_put_contents($mana_conf, $conf);

        // Release the attack radio from NetworkManager so hostapd can own it,
        // then launch hostapd-mana in the background (it needs no TTY). Logs go
        // to the module log. AF_PACKET (granted to the php-fpm unit) is required
        // for the EAPOL frames.
        $exec = "$bin_nmcli dev set $iface managed no";
        exec_fruitywifi($exec);

        $exec = "$bin_hostapd_mana $mana_conf >> $mod_logs 2>&1 &";
        exec_fruitywifi($exec);

    } else if ($action == "stop") {

        $exec = "pkill -f 'hostapd-mana ".$mana_conf."'";
        exec_fruitywifi($exec);

        // give the radio back to NetworkManager
        $exec = "$bin_nmcli dev set $iface managed yes";
        exec_fruitywifi($exec);

        if (is_file($mod_logs) && filesize($mod_logs) > 0) {
            $exec = "$bin_cp $mod_logs $mod_logs_history".gmdate("Ymd-H-i-s").".log";
            exec_fruitywifi($exec);
            $exec = "$bin_echo '' > $mod_logs";
            exec_fruitywifi($exec);
        }
    }
}

if ($page == "status") {
    header('Location: ../../../action.php');
} else {
    header('Location: ../../action.php?page='.$mod_name);
}

?>

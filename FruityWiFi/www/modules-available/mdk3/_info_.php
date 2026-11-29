<?php
$mod_name="mdk3";
$mod_version="1.8";
$mod_path="/usr/share/fruitywifi/www/modules/$mod_name";
$mod_logs="$log_path/$mod_name.log"; 
$mod_logs_history="$mod_path/includes/logs/";
$mod_panel="show";
$mod_isup="ps auxww | grep mdk3 | grep -v -e grep";
$mod_alias="mdk3";

# OPTIONS
$mod_mdk3_iface="wlan1";   // ATTACK radio -- put into monitor mode on start.
                          // Must be a dedicated, NM-unmanaged radio (radio roles).

# EXEC
$bin_mdk3 = "/usr/sbin/mdk3";
$bin_echo = "/bin/echo";
$bin_killall = "/usr/bin/killall";
$bin_cp = "/bin/cp";
$bin_chmod = "/bin/chmod";
?>

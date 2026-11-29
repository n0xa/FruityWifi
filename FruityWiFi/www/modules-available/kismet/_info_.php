<?php
$mod_name="kismet";
$mod_version="2.0";
$mod_path="/usr/share/fruitywifi/www/modules/$mod_name";
$mod_logs="$log_path/$mod_name.log";
$mod_logs_history="$mod_path/includes/logs";
$mod_panel="show";
$mod_isup="pgrep -x kismet | head -1";
$mod_alias="Kismet";

# OPTIONS
# Modern kismet (post-2015, two rewrites later) is a standalone daemon with its
# own web UI (:$mod_kismet_webport) and REST API. This module does NOT reimplement
# it -- it starts the daemon if nothing is already running (so it defers to an
# externally-managed kismet, e.g. conzeil's conzeil-kismet@<iface> unit) and
# deep-links kismet's own UI.
$mod_kismet_iface="wlan1";   // source radio (kismet puts it into monitor itself)
$mod_kismet_webport="2501";

# EXEC
$bin_kismet = "/usr/bin/kismet";
$bin_gpsd = "/usr/sbin/gpsd";
$bin_killall = "/usr/bin/killall";
$bin_rm = "/bin/rm";
?>

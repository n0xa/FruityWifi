<?php
$mod_name="bettercap";
$mod_version="2.0";
$mod_path="/usr/share/fruitywifi/www/modules/$mod_name";
$mod_logs="$log_path/$mod_name.log";
$mod_logs_history="$mod_path/includes/logs/";
$mod_panel="show";
$mod_type="module";
$mod_isup="ps aux|grep -E 'bettercap -iface' | grep -v grep | awk '{print $2}'";
$mod_alias="BetterCap";

# OPTIONS (bettercap 2.x)
# Saved via the api module's config endpoint, which rewrites the vars below.
$mod_bc_iface="wlan1";    // ATTACK radio -- NEVER the management link. bettercap
                         // arp.spoof on the mgmt iface disrupts your own link.
$mod_bc_recon="1";        // net.probe on  -- active host/service discovery
$mod_bc_sniff="1";        // net.sniff on  -- passive traffic/credential sniff
$mod_bc_sniff_local="0";  // also sniff this host's own traffic
$mod_bc_spoof="0";        // arp.spoof on  -- ARP MITM (OFF unless targets set)
$mod_bc_targets="";       // arp.spoof.targets -- REQUIRED for spoof (scope control)
$mod_bc_fullduplex="0";   // arp.spoof.fullduplex -- also spoof the gateway
$mod_bc_ban="0";          // arp.spoof.ban -- block targets instead of forwarding
$mod_bc_proxy="0";        // http.proxy on
$mod_bc_sslstrip="0";     // http.proxy sslstrip (largely defeated by HSTS today)

# EXEC
$bin_bettercap = "/usr/bin/bettercap";
$bin_tmux = "/usr/bin/tmux";
$bc_session = "czananas_bettercap";
$bin_rm = "/bin/rm";
$bin_echo = "/bin/echo";
$bin_touch = "/bin/touch";
$bin_mv = "/bin/mv";
$bin_sed = "/bin/sed";
$bin_killall = "/usr/bin/killall";
$bin_cp = "/bin/cp";
?>

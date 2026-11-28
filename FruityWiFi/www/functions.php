<?php 
/*
    Copyright (C) 2013-2021 xtr4nge [_AT_] gmail.com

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

# [Verifica characteres -> [a-z0-9-_. ] ]
function regex_standard($var, $url, $regex_extra) {

    // PHP 8: a missing request parameter arrives as null, and passing null to
    // preg_match() is deprecated. Treat null as an empty string (which the
    // pattern below accepts).
    $var = (string) $var;

    $regex_extra = implode("\\", str_split($regex_extra));

    // Fully anchored whitelist: the ENTIRE value must consist of allowed
    // characters (or be empty). The previous pattern was not anchored at the
    // end, so it only checked that the value *started* with allowed characters
    // -- e.g. "wlan0; rm -rf /" passed and reached the shell. The character
    // whitelist (no ; | & ` $ ( ) etc.) is the real control; the length cap is
    // generous enough for legitimate inputs such as the 40-char API token and
    // WPA passphrases (up to 63 chars).
    //
    // Anchor with \A ... \z (not ^ ... $): in PCRE a bare `$` also matches just
    // before a trailing newline, so "wlan0\n<injected>" would slip past. \z
    // matches only at the very end of the string, so a trailing newline fails.
    $regex = "/\A(?:[a-z0-9 $regex_extra]{1,128})?\z/i";
    //$regex = "/(?i)(^[a-z0-9]{1,20}$)|(^$)/";

    //$referer = $_SERVER['HTTP_REFERER'];

    if (preg_match($regex, $var) == 0) {

        //header("Location: ".$referer."?error=1");
        echo "<script>window.location = '$url?msg=1';</script>";
        //echo "<script>window.location = '$url?msg=1&debug=$var&regex=$regex&extra=$regex_extra';</script>";

        exit;

    } 

}

// Non-disableable backstop: every privileged command FruityWiFi builds is a
// single shell line. A newline, carriage return or NUL in the string can only
// come from injected input that slipped past (or around) regex_standard(), and
// it is exactly how a second command gets smuggled in. Refuse to run such a
// string regardless of the $regex config. This does NOT reject the pipes /
// redirects the app legitimately uses -- only control characters.
function fw_exec_is_safe($exec) {
    return (strpbrk((string) $exec, "\n\r\0") === false);
}

function exec_fruitywifi($exec) {

    if (!fw_exec_is_safe($exec)) {
        error_log("exec_fruitywifi: refused command containing a control character");
        return false;
    }

    $exec_mode = "sudo";

    if ($exec_mode == "danger") {
    
        $bin_exec = "/usr/share/fruitywifi/bin/danger";
        exec("$bin_exec \"" . $exec . "\"", $output);
        return $output;
        
    } else if ($exec_mode == "sudo") {
    
        $bin_exec = "/usr/bin/sudo";
        exec("$bin_exec sh -c \"$exec\"", $output);
        return $output;
    
    } else {
        return false;
    }
    
}

function exec_fruitywifi_env($exec) {

    if (!fw_exec_is_safe($exec)) {
        error_log("exec_fruitywifi_env: refused command containing a control character");
        return false;
    }

    # Construct our new PATH.
    $RBENV_ROOT="/root/.rbenv";
    $ROOT_PATH="/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin";
    $ROOT_PATH="$RBENV_ROOT/shims:$RBENV_ROOT/bin:$ROOT_PATH";

    $exec_mode = "sudo";

    if ($exec_mode == "danger") {
    
        $bin_exec = "/usr/share/fruitywifi/bin/danger";
        exec("$bin_exec \"" . $exec . "\"", $output);
        return $output;
    
    } else if ($exec_mode == "sudo") {
    
        $bin_exec = "/usr/bin/sudo";
        exec("$bin_exec env PATH=\"$ROOT_PATH\" sh -c \"$exec\"", $output);
        return $output;
    
    } else {
        return false;
    }
    
}

function setToken() {
    $token = sha1(microtime(true).mt_rand(10000,90000));
    return $token;
}

function module_deb($mod_name) {
    $module="fruitywifi-module-$mod_name";
    
    $exec = "apt-cache policy $module";
    exec($exec, $output);
    
    //print_r($output);
    
    if(empty($output)) {
    //echo "none...";
    return 0;
    } else {
    
    $installed = explode(" ", trim($output[1]));
    $candidate = explode(" ", trim($output[2]));
    
    if( $installed[1] == $candidate[1] ) {
        //echo "installed...";
        return 1;
    } else if( $installed[1] == "(none)" ) {
        //echo "install...";
        return 2;   
    } else {
        //echo "upgrade...";
        return 3;
    }
    
    }    
}

function start_monitor_mode($iface) {
    // START MONITOR MODE (mon0)
    //$iface_mon0 = exec("/sbin/ifconfig |grep mon0");
    
    stop_monitor_mode($iface);
    
    //if ($iface_mon0 == "") {
        //$exec = "/usr/sbin/airmon-ng start $iface";
        
        $exec = "rfkill unblock wifi; sudo rfkill unblock all";
        exec_fruitywifi($exec);
        
        $exec = "ifconfig $iface down";
        exec_fruitywifi($exec);
        
        $phy = getPHY($iface);
        $exec = "iw phy $phy interface add mon0 type monitor";
        exec_fruitywifi($exec);
        
        sleep(1);
        
        $exec = "ifconfig mon0 down";
        exec_fruitywifi($exec);
        
        $exec = "iwconfig mon0 mode monitor";
        exec_fruitywifi($exec);
        
        $exec = "ifconfig mon0 up";
        exec_fruitywifi($exec);
        
     //}
}

function stop_monitor_mode($iface) {
    // STOP MONITOR MODE (mon0)
    $iface_mon0 = exec("/sbin/ifconfig |grep mon0");
    if ($iface_mon0 != "") {
        $exec = "/usr/sbin/airmon-ng stop mon0";
        exec_fruitywifi($exec);
    }
}

function getPHY($iface) {
    $exec = "iw dev | egrep 'phy|Interface' | tr '\\\n' '|' | tr '\\\t' ' ' | sed 's/| Interface//g'";
    exec($exec, $output);
    $temp = explode("|", $output[0]);
    for ($i=0; $i < count($temp); $i++) {
        $sub = explode(" ", $temp[$i]);
        if ($sub[1] == $iface) return trim(str_replace("#","",$sub[0]));
    }
    return "-";
}

function open_file($filename) {

    if ( file_exists($filename) ) {
        if ( 0 < filesize( $filename ) ) {
            $fh = fopen($filename, "r"); // or die("Could not open file.");
            $data = fread($fh, filesize($filename)); // or die("Could not read file.");
            fclose($fh);
            return $data;
        }
    }

}

function start_iface($iface, $ip, $gw) {

    $bin_danger = "/usr/share/fruitywifi/bin/danger";

    // START MONITOR MODE (mon0)
    $iface_mon0 = exec("/sbin/ifconfig |grep mon0");
    //if ($iface_mon0 == "") {
        $exec = "/usr/bin/sudo /sbin/ifconfig $iface $ip";
        //exec("$bin_danger \"" . $exec . "\"", $output); //DEPRECATED
        exec_fruitywifi($exec);
    //}

    if (trim($gw) != "") {
        $exec = "/usr/bin/sudo /sbin/route add default gw $gw";
        //exec("$bin_danger \"" . $exec . "\"", $output); //DEPRECATED
        exec_fruitywifi($exec);
    }

}

function stop_iface($iface, $ip, $gw) {

    $bin_danger = "/usr/share/fruitywifi/bin/danger";

    // START MONITOR MODE (mon0)
    $iface_mon0 = exec("/sbin/ifconfig |grep mon0");
    //if ($iface_mon0 != "") {
        $exec = "/usr/bin/sudo /sbin/ifconfig $iface 0.0.0.0";
        //exec("$bin_danger \"" . $exec . "\"", $output); //DEPRECATED
        exec_fruitywifi($exec);
    //}

}

function getIfaceNAME() {
    /*    
    $ifaces = exec("/sbin/ifconfig -a | cut -c 1-8 | sort | uniq -u |grep -v lo|sed ':a;N;$!ba;s/\\n/|/g'");
    $ifaces = str_replace(" ","",$ifaces);
    $ifaces = explode("|", $ifaces);
    */
    
    $exec = "/usr/bin/python3 /usr/share/fruitywifi/utils/network.py -t getifacename | grep -v lo";
    unset($output);
    exec($exec, $output);
    return $output;
}

function getIfaceIP($iface) {
    //$tmp_ip = exec("/sbin/ifconfig $io_in_iface | grep 'inet addr:' | cut -d: -f2 |awk '{print $1}'");
    //$ip = exec("/sbin/ifconfig $ifaces[$i] | grep 'inet addr:' | cut -d: -f2 |awk '{print $1}'");
    $exec = "/usr/bin/python3 /usr/share/fruitywifi/utils/network.py -t getifaceip -i $iface";
    unset($output);
    exec($exec, $output);
    return $output[0];
}

function getIfaceMAC($iface) {
    $exec = "/usr/bin/python3 /usr/share/fruitywifi/utils/network.py -t getifacemac -i $iface";
    unset($output);
    exec($exec, $output);
    return $output[0];
}

?>

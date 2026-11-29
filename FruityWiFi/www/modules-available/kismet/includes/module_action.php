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
    regex_standard($_GET["file"] ?? "", "../msg.php", $regex_extra);
    regex_standard($_GET["action"] ?? "", "../msg.php", $regex_extra);
    regex_standard($_GET["install"] ?? "", "../msg.php", $regex_extra);
}

$service = $_GET['service'] ?? "";
$action = $_GET['action'] ?? "";
$page = $_GET['page'] ?? "";
$install = $_GET['install'] ?? "";

/*
 * Thin orchestration for modern kismet. We never run a second kismet: if one is
 * already up (e.g. conzeil's conzeil-kismet@<iface> unit) we leave it alone and
 * just deep-link its web UI from index.php. Otherwise we start the daemon with
 * the configured source radio; kismet puts that interface into monitor itself.
 */

if ($service == "kismet") {

    if ($action == "start") {

        $running = exec($mod_isup);
        if ($running == "") {
            $exec = "$bin_kismet --no-ncurses -s -c $mod_kismet_iface >> $mod_logs 2>&1 &";
            exec_fruitywifi($exec);
        }
        // else: an externally-managed kismet is already running -- defer to it.

    } else if ($action == "stop") {

        $exec = "$bin_killall kismet";
        exec_fruitywifi($exec);
    }
}

if ($service == "gpsd") {
    if ($action == "start") {
        $exec = "/etc/init.d/gpsd restart";
        exec_fruitywifi($exec);
    } else if ($action == "stop") {
        $exec = "$bin_killall gpsd";
        exec_fruitywifi($exec);
    }
}

if ($page == "status") {
    header('Location: ../../../action.php');
} else {
    header('Location: ../../action.php?page='.$mod_name);
}

?>

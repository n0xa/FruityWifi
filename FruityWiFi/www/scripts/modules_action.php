<?php
/*
    Copyright (C) 2013-2014 xtr4nge [_AT_] gmail.com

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

include "../login_check.php";
include "../config/config.php";
include "../functions.php";

/*
 * Modules are now vendored into the repository under www/modules-available/
 * and activated with a symlink into www/modules/ (the "enabled" set that the
 * rest of the app reads and serves), mirroring Debian's sites-available /
 * sites-enabled layout. No network fetch happens here any more: enabling a
 * module is a local, offline symlink operation and the status returned below
 * reflects what actually happened on disk (closes the old unconditional
 * "mod-installed" success bug).
 */

$modules_available = "/usr/share/fruitywifi/www/modules-available";
$modules_enabled   = "/usr/share/fruitywifi/www/modules";

$output = array();

// Checking GET variables...
if ($regex == 1) {
    regex_standard($_GET["action"] ?? "", "../msg.php", $regex_extra);
    regex_standard($_GET["module"] ?? "", "../msg.php", $regex_extra);
}

$action = $_GET["action"] ?? "";
$module = $_GET["module"] ?? "";

// The module name becomes a filesystem path below, so constrain it to a plain
// slug and require that it actually exists in the vendored catalogue.
if ($module === "" || !preg_match('/^[a-z0-9_]+$/i', $module)) {
    $output[0] = "invalid-module";
    echo json_encode($output);
    exit;
}

if (!is_dir("$modules_available/$module")) {
    $output[0] = "unknown-module";
    echo json_encode($output);
    exit;
}

$target = "$modules_enabled/$module";

// "install" is kept as an alias for "enable" so older links keep working.
if ($action == "enable" || $action == "install") {

    if (is_link($target) || file_exists($target)) {
        $output[0] = "already-enabled";
    } else {
        // Relative link so the enabled set survives the tree being relocated.
        $exec = "ln -s ../modules-available/$module $modules_enabled/$module";
        exec_fruitywifi($exec);
        clearstatcache();
        $output[0] = is_link($target) ? "mod-enabled" : "enable-failed";
    }

    echo json_encode($output);
    exit;
}

// "remove" is kept as an alias for "disable". Disabling only drops the symlink;
// the vendored module stays in modules-available/ ready to be re-enabled.
if ($action == "disable" || $action == "remove") {

    if (is_link($target)) {
        $exec = "rm -f $modules_enabled/$module";
        exec_fruitywifi($exec);
        clearstatcache();
        $output[0] = is_link($target) ? "disable-failed" : "mod-disabled";
    } else if (is_dir($target)) {
        // A real directory here (not a symlink) is a legacy fetch-installed
        // module. Leave it in place rather than deleting user data.
        $output[0] = "not-a-symlink";
    } else {
        $output[0] = "already-disabled";
    }

    echo json_encode($output);
    exit;
}

$output[0] = "unknown-action";
echo json_encode($output);
exit;
?>

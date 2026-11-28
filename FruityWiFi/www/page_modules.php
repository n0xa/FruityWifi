<?php
/*
	Copyright (C) 2013-2015 xtr4nge [_AT_] gmail.com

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
<?php include "header.php"; ?>
<!DOCTYPE HTML>
<html lang="en">
<head>
	<meta charset="utf-8">
    <meta http-equiv="X-UA-Compatible" content="IE=edge">
    <meta name="viewport" content="width=device-width, initial-scale=1">
	<meta name="apple-mobile-web-app-capable" content="yes">
	<title>FruityWifi</title>
</head>
<link rel="stylesheet" href="css/jquery-ui.css">
<script src="js/jquery.js"></script>
<script src="js/jquery-ui.js"></script>
<script>
function openDialog(action, module, version) {
  $(function() {
    if (action == "enable") {
        msg = "Enabling";
    } else {
        msg = "Disabling";
    }
    dialog.style.visibility = "visible";
    $('#dialog').html("<br>" + msg + " " + module + " module <br>" + "<img src='img/loader-wide.gif'>");

    $( "#dialog" ).dialog({
        modal: true
        });
    getData(action, module, version);
  });
}
</script>

<?php include "menu.php" ?>

<div id="dialog" title="Wait" style="vertical-align: middle; text-align: center; visibility: hidden"></div>
<div id="data" title="Basic dialog" style="visibility: hidden"></div>
<script>
function getData(action, module, version) {
    $.ajax({
        type: 'GET',
        url: 'scripts/modules_action.php',
        data: 'action='+action+'&module='+module+'&version='+version,
        dataType: 'json',
        success: function (data) {
            console.log(data);
            $('#data').html('');
            location.href = location.href;
        }
    });
}
</script>

<br>

<?php

include "functions.php";

/*
 * Modules ship vendored in www/modules-available/ and are activated by a
 * symlink in www/modules/ (the "enabled" set). This page lists the local
 * catalogue and lets you enable/disable each one; nothing is fetched over the
 * network. mod_name / mod_version are read out of each _info_.php by regex so
 * we don't execute 43 modules' bootstrap code (and clobber globals) just to
 * render a list.
 */

$modules_available = "/usr/share/fruitywifi/www/modules-available";
$modules_enabled   = "/usr/share/fruitywifi/www/modules";

function module_meta($info_file) {
	$meta = array("name" => "", "version" => "");
	$src = is_readable($info_file) ? file_get_contents($info_file) : "";
	if (preg_match('/\$mod_name\s*=\s*"([^"]*)"/', $src, $m))    $meta["name"] = $m[1];
	if (preg_match('/\$mod_version\s*=\s*"([^"]*)"/', $src, $m)) $meta["version"] = $m[1];
	return $meta;
}

$modules = array();
if (is_dir($modules_available)) {
	foreach (glob("$modules_available/*", GLOB_ONLYDIR) as $dir) {
		$slug = basename($dir);
		$meta = module_meta("$dir/_info_.php");
		if ($meta["name"] === "") $meta["name"] = $slug;
		$modules[$slug] = $meta;
	}
	ksort($modules);
}

$enabled_count = 0;
foreach ($modules as $slug => $meta) {
	if (is_link("$modules_enabled/$slug")) $enabled_count++;
}
?>

<style>
.module-list { width:100%; border-collapse:collapse; font-size:14px; }
.module-list th, .module-list td { padding:6px 8px; text-align:left; vertical-align:middle; }
.module-list thead th { border-bottom:1px solid #ccc; font-weight:bold; }
.module-list tbody tr { border-bottom:1px solid #eee; }
.module-list td.name { font-weight:bold; white-space:nowrap; }
.module-list td.ver { color:#666; white-space:nowrap; }
.module-list td.act { white-space:nowrap; }
.module-list .st-on  { color:#1a7f37; font-weight:bold; }
.module-list .st-off { color:#999; }
.module-list td.act a { text-decoration:none; }
</style>
<div class="rounded-top" align="center"> Modules (<?=$enabled_count?> enabled / <?=count($modules)?> available) </div>
<div class="rounded-bottom">
    <table class="module-list">
    <thead>
        <tr><th>Module</th><th>Ver</th><th>Status</th><th>Action</th></tr>
    </thead>
    <tbody>
    <?php
    foreach ($modules as $slug => $meta) {
        $enabled = is_link("$modules_enabled/$slug");
        $name    = htmlspecialchars($meta["name"]);
        $version = htmlspecialchars($meta["version"]);

        echo "<tr>";
        echo "<td class='name'>$name</td>";
        echo "<td class='ver'>$version</td>";

        if ($enabled) {
            echo "<td><span class='st-on'>enabled</span></td>";
            echo "<td class='act'>"
                . "<a href='javascript:void(0)' onclick=\"openDialog('disable','".$slug."','');\">disable</a>"
                . " &nbsp;&middot;&nbsp; <a href='modules/$slug/'>view</a>"
                . "</td>";
        } else {
            echo "<td><span class='st-off'>disabled</span></td>";
            echo "<td class='act'><a href='javascript:void(0)' onclick=\"openDialog('enable','".$slug."','');\">enable</a></td>";
        }
        echo "</tr>";
    }
    if (count($modules) == 0) {
        echo "<tr><td colspan='4'>No modules found under modules-available/.</td></tr>";
    }
    ?>
    </tbody>
    </table>
</div>
<br>
</html>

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
<?php

session_start();

include "users.php";
include "config/config.php";
include "auth.php";

$user = isset($_POST["user"]) ? $_POST["user"] : "";
$pass = isset($_POST["pass"]) ? $_POST["pass"] : "";

switch($_SERVER['REQUEST_METHOD'])
{
	case 'GET': $token = isset($_GET["token"]) ? $_GET["token"] : ""; break;
	case 'POST': $token = isset($_POST["token"]) ? $_POST["token"] : ""; break;
	default: $token = "";
}

$authenticated = false;
$auth_id = "";

if ($token !== "" && fw_token_verify($token, $api_token)) {
	// Token (API) login: used by non-browser clients, so CSRF does not apply.
	$authenticated = true;
	$auth_id = "token";
} else if ($user !== "" && isset($users[$user])) {
	// Interactive login: require a valid CSRF token and password.
	$csrf = isset($_POST["csrf_token"]) ? $_POST["csrf_token"] : "";
	if (fw_csrf_validate($csrf) && fw_password_verify($pass, $users[$user])) {
		$authenticated = true;
		$auth_id = $user;
	}
}

if ($authenticated) {
	// Regenerate the session id on privilege change to prevent fixation.
	session_regenerate_id(true);
	$_SESSION["user_id"] = $auth_id;

	// Force a password change while the shipped default (admin/admin) is still
	// in place. Only for interactive logins -- an API token client can't use
	// the web form and authenticates with a separate secret. Combined with the
	// "web = root" surface (#2), a default password means remote root by
	// default, so we gate the whole UI until it is changed (#3).
	if ($auth_id !== "token" && fw_password_verify("admin", $users["admin"] ?? "")) {
		$_SESSION["must_change_password"] = 1;
		header('Location: change_password.php');
		exit;
	}

	header('Location: page_status.php');
} else {
	header('Location: index.php?error=1');
}
exit;

?>
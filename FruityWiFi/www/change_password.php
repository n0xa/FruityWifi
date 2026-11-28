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

if (!isset($_SESSION["user_id"])) {
	header('Location: /logout.php');
	exit;
}

include "config/config.php";
include "auth.php";

$error = "";

// Passwords are only ever bcrypt-hashed (never interpolated into a shell), so
// we deliberately do NOT run regex_standard() on them -- that would cap the
// usable character set and weaken the password. We enforce our own policy.
if ($_SERVER["REQUEST_METHOD"] === "POST") {
	$csrf   = $_POST["csrf_token"] ?? "";
	$new    = $_POST["pass_new"] ?? "";
	$repeat = $_POST["pass_new_repeat"] ?? "";

	if (!fw_csrf_validate($csrf)) {
		$error = "Session expired, please try again.";
	} else if (strlen($new) < 8) {
		$error = "Password must be at least 8 characters.";
	} else if ($new !== $repeat) {
		$error = "Passwords do not match.";
	} else if (strtolower($new) === "admin") {
		$error = "Choose something other than the default password.";
	} else {
		$new_hash = password_hash($new, PASSWORD_DEFAULT);
		$path = __DIR__ . "/users.php";
		$src = file_get_contents($path);
		$src = preg_replace_callback(
			'/\$users\s*\[\s*["\']admin["\']\s*\]\s*=\s*["\'].*?["\']\s*;/',
			function ($mm) use ($new_hash) {
				return '$users["admin"]=' . var_export($new_hash, true) . ';';
			},
			$src, 1, $cnt);
		if ($cnt > 0 && @file_put_contents($path, $src) !== false) {
			unset($_SESSION["must_change_password"]);
			header('Location: page_status.php');
			exit;
		} else {
			// Most often this is the read-only /usr mount (ProtectSystem=full)
			// without the ReadWritePaths drop-in.
			$error = "Could not write users.php (is the app tree writable?).";
		}
	}
}

$fw_csrf = fw_csrf_token();
?>
<!DOCTYPE HTML>
<html lang="en">
<head>
	<meta charset="utf-8">
	<meta name="viewport" content="width=device-width, initial-scale=1">
	<title>FruityWifi — Set a password</title>
	<link href="style.css" rel="stylesheet" type="text/css">
	<style>
		body { font-family: sans-serif; }
		.cp-box { max-width: 420px; margin: 48px auto; padding: 0 16px; }
		.cp-box h2 { margin-bottom: 4px; }
		.cp-box p.note { color:#666; font-size:14px; margin-top:0; }
		.cp-box input[type=password] { display:block; width:100%; box-sizing:border-box; padding:8px; margin:8px 0; }
		.cp-box button { padding:8px 16px; }
		.cp-err { color:#b00; font-size:14px; }
	</style>
</head>
<body>
	<div class="cp-box">
		<h2>Set a new password</h2>
		<p class="note">This device still uses the default <b>admin/admin</b> login. Because the web UI can run privileged commands, you must set a password before continuing.</p>
		<?php if ($error !== "") echo "<p class='cp-err'>" . htmlspecialchars($error) . "</p>"; ?>
		<form action="change_password.php" method="post" autocomplete="off">
			<input type="hidden" name="csrf_token" value="<?php echo htmlspecialchars($fw_csrf, ENT_QUOTES); ?>"/>
			<input type="password" name="pass_new" placeholder="new password (min 8 chars)" autocomplete="new-password"/>
			<input type="password" name="pass_new_repeat" placeholder="repeat new password" autocomplete="new-password"/>
			<button type="submit">Set password</button>
		</form>
	</div>
</body>
</html>

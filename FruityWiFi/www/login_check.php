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

if(!isset($_SESSION)) {
	session_start();
}

if (!isset($_SESSION["user_id"])) {
    header('Location: /logout.php');
	exit;
}

// If a forced password change is pending (default credentials still in use),
// confine the session to the change-password page until it is done. logout.php
// and change_password.php are exempt so this can't loop.
if (!empty($_SESSION["must_change_password"])) {
    $self = basename($_SERVER["SCRIPT_NAME"] ?? "");
    if ($self !== "change_password.php" && $self !== "logout.php") {
        header('Location: /change_password.php');
        exit;
    }
}

// Once any forced password change is done, force the first-run engagement scope.
// The device ships fail-closed (no scope); confine the session to scope_setup.php
// until a mode is chosen (docs/DESIGN-czananas.md §5.2 -- the LCD has the same
// pre-menu gate). scope_is_configured() reads the file, so the gate self-clears.
if (empty($_SESSION["must_change_password"])) {
    require_once __DIR__ . "/engagement_scope.php";
    if (!scope_is_configured()) {
        $self = basename($_SERVER["SCRIPT_NAME"] ?? "");
        $exempt = array("scope_setup.php", "change_password.php", "logout.php");
        if (!in_array($self, $exempt, true)) {
            header('Location: /scope_setup.php');
            exit;
        }
    }
}
?>
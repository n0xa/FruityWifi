<?php
/*
	Copyright (C) 2013-2015  xtr4nge [_AT_] gmail.com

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

/*
	Authentication helpers.

	These replace the old inline `$users[$user] == md5($pass)` check, which
	used unsalted MD5 and a loose (==) comparison vulnerable to PHP type
	juggling. Verification is backward compatible: a stored value created by
	password_hash() (bcrypt/argon2) is verified with password_verify(), while
	a legacy 32-char MD5 hash is still accepted via a constant-time compare so
	existing installs keep working. Generate a modern hash for users.php with:

	    php -r 'echo password_hash("yourpassword", PASSWORD_DEFAULT), "\n";'
*/

// Verify a plaintext password against a stored hash (modern or legacy MD5).
function fw_password_verify($plain, $stored) {
	if (!is_string($stored) || $stored === "" || !is_string($plain)) {
		return false;
	}

	$info = password_get_info($stored);
	if (!empty($info["algo"])) {
		// Modern hash produced by password_hash().
		return password_verify($plain, $stored);
	}

	// Legacy unsalted MD5 hash: compare in constant time.
	if (preg_match('/^[a-f0-9]{32}$/i', $stored)) {
		return hash_equals(strtolower($stored), md5($plain));
	}

	return false;
}

// Report whether a stored hash is a legacy MD5 that should be upgraded.
function fw_password_is_legacy($stored) {
	if (!is_string($stored)) {
		return false;
	}
	$info = password_get_info($stored);
	return empty($info["algo"]) && (bool) preg_match('/^[a-f0-9]{32}$/i', $stored);
}

// Constant-time API-token comparison; both sides must be non-empty.
function fw_token_verify($provided, $expected) {
	if (!is_string($provided) || !is_string($expected)) {
		return false;
	}
	if ($provided === "" || $expected === "") {
		return false;
	}
	return hash_equals($expected, $provided);
}

// Return the per-session CSRF token, creating it on first use.
function fw_csrf_token() {
	if (session_status() !== PHP_SESSION_ACTIVE) {
		session_start();
	}
	if (empty($_SESSION["csrf_token"])) {
		$_SESSION["csrf_token"] = bin2hex(random_bytes(32));
	}
	return $_SESSION["csrf_token"];
}

// Validate a submitted CSRF token against the session token.
function fw_csrf_validate($provided) {
	if (empty($_SESSION["csrf_token"]) || !is_string($provided) || $provided === "") {
		return false;
	}
	return hash_equals($_SESSION["csrf_token"], $provided);
}

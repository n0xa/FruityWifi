<?php 
/*
	Copyright (C) 2013  xtr4nge [_AT_] gmail.com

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
// Default credentials: admin:admin (change this immediately).
// Hashes are verified by auth.php and may be either a modern password_hash()
// value (bcrypt/argon2, as below) or a legacy 32-char MD5 hash (still accepted
// for backward compatibility). Generate a new hash with:
//   php -r 'echo password_hash("yourpassword", PASSWORD_DEFAULT), "\n";'
$users["admin"]='$2y$12$MljVoP8mxbK964EppOLqX./CpAud1.dUhe0SVAnIZpigMOIxbHrL.'; //admin
?>

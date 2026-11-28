<?php
include "../config/config.php";

$filename = "$log_path/dhcp.leases";
$data = (is_readable($filename) && filesize($filename) > 0) ? file_get_contents($filename) : "";

$output = array();
foreach (explode("\n", $data) as $line) {
	if (trim($line) === "") {
		continue;
	}
	// dnsmasq lease line: <expiry> <mac> <ip> <hostname> <clientid>
	$tmp = explode(" ", $line);
	$output[] = ($tmp[2] ?? "") . " " . ($tmp[1] ?? "") . " " . ($tmp[3] ?? "");
}

echo json_encode($output);
?>

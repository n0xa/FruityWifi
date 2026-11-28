<?php

// Report everything except deprecations (the bundled nuSOAP is noisy);
// display_errors stays off in production (php-fpm), so these go to the log.
error_reporting(E_ALL & ~E_DEPRECATED);

//Set no caching
header("Expires: Mon, 1 Jan 1900 00:00:00 GMT");
header("Last-Modified: " . gmdate("D, d M Y H:i:s") . " GMT");
header("Cache-Control: no-store, no-cache, must-revalidate");
header("Cache-Control: post-check=0, pre-check=0", false);
header("Pragma: no-cache");

//Baseline security headers
header("X-Frame-Options: SAMEORIGIN");
header("X-Content-Type-Options: nosniff");
header("Referrer-Policy: no-referrer");
?>
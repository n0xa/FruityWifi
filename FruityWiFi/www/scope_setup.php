<?php
/*
    CZAnanas first-run engagement-scope gate (docs/DESIGN-czananas.md §5.2, §6).

    The device ships with NO scope (fail-closed). Before the dashboard is usable,
    the operator must define one -- the web analogue of the LCD's pre-menu scope
    gate. login_check.php confines the session here until a mode is chosen; this
    page is reached only after any forced password change is done.

    Standalone (no menu): the session is confined, like change_password.php.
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
include "engagement_scope.php";

$error = "";

if ($_SERVER["REQUEST_METHOD"] === "POST") {
    $csrf    = $_POST["csrf_token"] ?? "";
    $mode    = $_POST["mode"] ?? "";
    $clients = preg_split('/[\s,]+/', (string)($_POST["clients"] ?? ""), -1, PREG_SPLIT_NO_EMPTY);
    $ssids   = preg_split('/\r\n|\r|\n/',  (string)($_POST["ssids"] ?? ""), -1, PREG_SPLIT_NO_EMPTY);
    $allow_b = !empty($_POST["allow_broadcast"]);

    if (!fw_csrf_validate($csrf)) {
        $error = "Session expired, please try again.";
    } else if (!in_array($mode, array("whitelist", "blacklist"), true)) {
        $error = "Choose whitelist or blacklist to define the engagement scope.";
    } else if ($mode === "whitelist" && empty($clients) && empty($ssids)) {
        $error = "Whitelist engages only listed targets — add at least one client MAC or SSID.";
    } else if (scope_save($mode, $clients, $ssids, $allow_b)) {
        header('Location: page_status.php');
        exit;
    } else {
        $error = "Could not write the scope file (is the app tree / conf writable?).";
    }
}

$s = scope_load();
$fw_csrf = fw_csrf_token();
// Default the mode to whitelist on first visit (safest offensive posture).
$mode_cur = ($s["mode"] !== "") ? $s["mode"] : "whitelist";
?>
<!DOCTYPE HTML>
<html lang="en">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>CZAnanas — Define engagement scope</title>
    <link href="style.css" rel="stylesheet" type="text/css">
    <style>
        body { font-family: sans-serif; }
        .ss-box { max-width: 520px; margin: 40px auto; padding: 0 16px; }
        .ss-box h2 { margin-bottom: 4px; }
        .ss-box p.note { color:#666; font-size:14px; margin-top:0; }
        .ss-box textarea { width:100%; box-sizing:border-box; font-family:monospace; padding:6px; }
        .ss-box .row { margin:12px 0; }
        .ss-box .row label.opt { display:block; margin:4px 0; }
        .ss-box button { padding:8px 16px; margin-top:8px; }
        .ss-err { color:#b00; font-size:14px; }
        .ss-foot { color:#666; font-size:13px; margin-top:16px; }
    </style>
</head>
<body>
    <div class="ss-box">
        <h2>Define the engagement scope</h2>
        <p class="note">This is an authorized-use tool. Before any offensive module can run, set the
        fail-closed scope that bounds what it may touch. Nothing runs until you do.</p>
        <?php if ($error !== "") echo "<p class='ss-err'>" . htmlspecialchars($error) . "</p>"; ?>

        <form action="scope_setup.php" method="post" autocomplete="off">
            <input type="hidden" name="csrf_token" value="<?php echo htmlspecialchars($fw_csrf, ENT_QUOTES); ?>"/>

            <div class="row">
                <b>Mode</b>
                <label class="opt"><input type="radio" name="mode" value="whitelist" <?php if ($mode_cur==="whitelist") echo "checked"; ?>>
                    <b>Whitelist</b> — engage <i>only</i> the listed targets (default; safest)</label>
                <label class="opt"><input type="radio" name="mode" value="blacklist" <?php if ($mode_cur==="blacklist") echo "checked"; ?>>
                    <b>Blacklist</b> — engage everything <i>except</i> the listed devices/SSIDs (protect guest wifi, fragile gear)</label>
            </div>

            <div class="row">
                <b>Client MACs</b> <span class="note">(one per line / space-separated)</span><br>
                <textarea name="clients" rows="4" placeholder="aa:bb:cc:dd:ee:ff"><?php echo htmlspecialchars(implode("\n", $s["clients"])); ?></textarea>
            </div>
            <div class="row">
                <b>SSIDs</b> <span class="note">(one per line)</span><br>
                <textarea name="ssids" rows="3" placeholder="GuestWiFi"><?php echo htmlspecialchars(implode("\n", $s["ssids"])); ?></textarea>
            </div>

            <div class="row">
                <label class="opt"><input type="checkbox" name="allow_broadcast" value="1" <?php if (!empty($s["allow_broadcast"])) echo "checked"; ?>>
                    <b>Allow broadcast actions</b> — permit whole-AP deauth / loud beacons / beacon floods.
                    Scope still bounds <i>which</i> AP; this permits the technique.</label>
            </div>

            <button type="submit">Save scope &amp; continue</button>
        </form>

        <p class="ss-foot">You can change this any time from the Scope page. An AP-scoped broadcast deauth is
        spoofed from the target AP to its own associated stations and cannot reach a bystander network; an
        untargeted sweep still requires broadcast enabled and is refused under whitelist.</p>
    </div>
</body>
</html>

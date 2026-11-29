<?php
/*
    CZAnanas engagement scope editor (issue #11, docs/DESIGN-czananas.md §5.2).
*/
?>
<?php include "header.php"; ?>
<!DOCTYPE HTML>
<html lang="en">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Engagement Scope</title>
    <link href="style.css" rel="stylesheet" type="text/css">
</head>
<script src="js/jquery.js"></script>
<?php include "login_check.php"; ?>
<?php include "menu.php" ?>
<?php
include "auth.php";
include "engagement_scope.php";

$msg = "";
if ($_SERVER["REQUEST_METHOD"] === "POST") {
    $csrf = $_POST["csrf_token"] ?? "";
    if (!fw_csrf_validate($csrf)) {
        $msg = "Session expired, please retry.";
    } else {
        $mode    = $_POST["mode"] ?? "";
        $clients = preg_split('/[\s,]+/', (string)($_POST["clients"] ?? ""), -1, PREG_SPLIT_NO_EMPTY);
        $ssids   = preg_split('/\r\n|\r|\n/',  (string)($_POST["ssids"] ?? ""), -1, PREG_SPLIT_NO_EMPTY);
        $allow_b = !empty($_POST["allow_broadcast"]);
        if (scope_save($mode, $clients, $ssids, $allow_b)) {
            $msg = "Scope saved.";
        } else {
            $msg = "Could not write the scope file (is conf/ writable?).";
        }
    }
}

$s = scope_load();
$fw_csrf = fw_csrf_token();
?>
<style>
  .scope-box { max-width: 560px; margin: 16px auto; padding: 0 16px; font-size: 14px; }
  .scope-box h2 { margin-bottom: 2px; }
  .scope-box textarea { width: 100%; box-sizing: border-box; font-family: monospace; }
  .scope-box .mode { margin: 8px 0; }
  .scope-box .mode label { margin-right: 16px; }
  .scope-note { color: #666; }
  .scope-msg { color: #1a7f37; font-weight: bold; }
  .scope-state { padding: 6px 8px; border-radius: 4px; display: inline-block; }
  .st-off { background:#fde8e8; color:#b00; }
  .st-wl  { background:#e8f5e9; color:#1a7f37; }
  .st-bl  { background:#fff4e5; color:#8a5a00; }
</style>
<div class="scope-box">
  <h2>Engagement Scope</h2>
  <p class="scope-note">The fail-closed allow/deny every offensive module honours before it fires. No scope = no offensive run.</p>
  <?php if ($msg !== "") echo "<p class='scope-msg'>".htmlspecialchars($msg)."</p>"; ?>

  <p>Current:
  <?php
    if ($s["mode"] === "whitelist")      echo "<span class='scope-state st-wl'>WHITELIST — only the listed targets are engaged</span>";
    else if ($s["mode"] === "blacklist") echo "<span class='scope-state st-bl'>BLACKLIST — everything except the listed items is engaged</span>";
    else                                 echo "<span class='scope-state st-off'>UNSET — offensive modules will refuse to start</span>";
  ?>
  </p>

  <form method="post" action="page_scope.php" autocomplete="off">
    <input type="hidden" name="csrf_token" value="<?php echo htmlspecialchars($fw_csrf, ENT_QUOTES); ?>"/>

    <div class="mode">
      <b>Mode</b><br>
      <label><input type="radio" name="mode" value="" <?php if ($s["mode"]==="") echo "checked"; ?>> none (fail-closed)</label>
      <label><input type="radio" name="mode" value="whitelist" <?php if ($s["mode"]==="whitelist") echo "checked"; ?>> whitelist (only these)</label>
      <label><input type="radio" name="mode" value="blacklist" <?php if ($s["mode"]==="blacklist") echo "checked"; ?>> blacklist (all except these)</label>
    </div>

    <b>Client MACs</b> <span class="scope-note">(one per line / space-separated)</span><br>
    <textarea name="clients" rows="5" placeholder="aa:bb:cc:dd:ee:ff"><?php echo htmlspecialchars(implode("\n", $s["clients"])); ?></textarea>
    <br><br>
    <b>SSIDs</b> <span class="scope-note">(one per line)</span><br>
    <textarea name="ssids" rows="4" placeholder="GuestWiFi"><?php echo htmlspecialchars(implode("\n", $s["ssids"])); ?></textarea>
    <br><br>
    <div class="mode">
      <label><input type="checkbox" name="allow_broadcast" value="1" <?php if (!empty($s["allow_broadcast"])) echo "checked"; ?>>
      <b>Allow broadcast actions</b></label>
      <span class="scope-note">— permit whole-AP deauth / loud beacons / beacon floods. Scope still bounds <i>which</i> AP; this permits the technique.</span>
    </div>
    <br>
    <button type="submit">Save scope</button>
  </form>

  <p class="scope-note" style="margin-top:14px;">
    Two axes. <b>Mode (which):</b> <b>whitelist</b> engages only the listed targets; <b>blacklist</b> engages
    everything except the listed devices/SSIDs (guest wifi, fragile gear). <b>Allow broadcast (how):</b> off,
    only individually-named clients are deauthed; on, broadcast-destination techniques are permitted — an
    AP-scoped deauth is spoofed from the target AP to its own associated stations and can't reach a bystander
    network. An <i>untargeted</i> sweep (amok, no target) still needs broadcast enabled and is refused under
    whitelist.
  </p>
</div>
</html>

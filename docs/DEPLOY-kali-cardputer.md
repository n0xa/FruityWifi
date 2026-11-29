# Deploying FruityWiFi on Kali (Cardputer Zero / Pi-class arm64)

Notes from deploying the `modernize-php8` branch to a Kali Rolling arm64
device (M5 Cardputer Zero, Pi-class, ~414 MB RAM) that already had nginx,
PHP 8.4 and dnsmasq. The upstream `install-FruityWiFi.sh` assumes a bare
Debian box and sysvinit; on a loaded systemd Kali box several of its steps
are destructive or interactive, so this guide does the setup manually.

## Target assumptions

- Kali Rolling, arm64, systemd.
- nginx already installed and running as `www-data`.
- PHP 8.4 CLI present; `php-fpm` **not** yet installed.
- dnsmasq present; `hostapd` **not** yet installed.
- A monitor/AP-capable Wi-Fi adapter (tested: Ralink RT5572, USB 148f:5572).
- Passwordless sudo for the deploying user.

## Why not just run install-FruityWiFi.sh here

| Installer step | Problem on this box | What we do instead |
|---|---|---|
| `cp nginx-setup/nginx.conf /etc/nginx/` | Overwrites the box's global nginx.conf | Install only the site into `sites-enabled/`, leave `nginx.conf` alone |
| FPM pool `listen.owner=fruitywifi` + nginx running as `fruitywifi` | Stock nginx runs as `www-data` and can't read a `fruitywifi`-owned socket | Set pool `listen.owner/group = www-data`; PHP still *runs* as `fruitywifi` |
| `openssl req -x509 ...` (no `-subj`) | Interactive prompt blocks the script | Add `-subj "/CN=fruitywifi.local"` |
| `pip install netifaces` | PEP 668 externally-managed error on Kali | Skip; use `python3-netifaces` from apt |
| `/etc/init.d/...` + `update-rc.d` | systemd box | Use `systemctl enable/restart` |

## Procedure

```bash
# 1. Missing packages only (this box already had nginx/php-cli/dnsmasq)
sudo apt-get update
sudo DEBIAN_FRONTEND=noninteractive apt-get -y install php-fpm php-curl php-xml php-soap hostapd

# 2. Get the modernized code
git clone --branch modernize-php8 https://github.com/n0xa/FruityWifi.git ~/fruitywifi-src
cd ~/fruitywifi-src
LOGP=/usr/share/fruitywifi/logs
PHPVER=$(php -r 'echo PHP_MAJOR_VERSION.".".PHP_MINOR_VERSION;')

# 3. System user that PHP runs as (has broad sudo - see Security)
sudo adduser --disabled-password --quiet --system --home /var/run/fruitywifi \
  --no-create-home --gecos "FruityWiFi" --group fruitywifi

# 4. Point logs at $LOGP (as the installer's sed steps do)
sudo sed -i "s,^\$log_path=.*,\$log_path=\"$LOGP\";,g" FruityWiFi/www/config/config.php
sed -i "s,^log-facility=.*,log-facility=$LOGP/dnsmasq.log,g"   FruityWiFi/conf/dnsmasq.conf
sed -i "s,^dhcp-leasefile=.*,dhcp-leasefile=$LOGP/dhcp.leases,g" FruityWiFi/conf/dnsmasq.conf
sed -i "s,^Defaults:fruitywifi logfile =.*,Defaults:fruitywifi logfile = $LOGP/sudo.log,g" sudo-setup/fruitywifi

# 5. sudoers (MUST end up root:root 0440 or sudo silently ignores it)
sudo cp -a sudo-setup/fruitywifi /etc/sudoers.d/fruitywifi
sudo chown root:root /etc/sudoers.d/fruitywifi
sudo chmod 440 /etc/sudoers.d/fruitywifi
sudo visudo -cf /etc/sudoers.d/fruitywifi

# 6. Deploy the app
sudo rm -rf /usr/share/fruitywifi
sudo cp -a FruityWiFi /usr/share/fruitywifi
sudo mkdir -p "$LOGP"
sudo ln -sfn "$LOGP" /usr/share/fruitywifi/www/logs
sudo chown -R fruitywifi:fruitywifi /usr/share/fruitywifi

# 7. nginx site only (ports 8000 http / 8443 https); do NOT touch nginx.conf
sudo cp nginx-setup/FruityWiFi /etc/nginx/sites-enabled/FruityWiFi

# 8. FPM pools, with the socket owned by the nginx user
sudo cp nginx-setup/fpm/8000.conf /etc/php/$PHPVER/fpm/pool.d/fruitywifi-8000.conf
sudo cp nginx-setup/fpm/8443.conf /etc/php/$PHPVER/fpm/pool.d/fruitywifi-8443.conf
sudo sed -i 's/^listen.owner = fruitywifi/listen.owner = www-data/; s/^listen.group = fruitywifi/listen.group = www-data/' \
  /etc/php/$PHPVER/fpm/pool.d/fruitywifi-8000.conf /etc/php/$PHPVER/fpm/pool.d/fruitywifi-8443.conf

# 9. Self-signed cert (non-interactive)
sudo mkdir -p /etc/nginx/ssl
sudo openssl req -x509 -nodes -days 825 -newkey rsa:2048 \
  -keyout /etc/nginx/ssl/nginx.key -out /etc/nginx/ssl/nginx.crt -subj "/CN=fruitywifi.local"

# 10. REQUIRED on Kali/Debian: the packaged php-fpm unit runs with
# ProtectSystem=full, which mounts /usr READ-ONLY for the service. The web
# app writes under /usr/share/fruitywifi (module install, config save, token
# regen, password change), and sudo does NOT escape that mount namespace, so
# every such write silently fails. Carve the tree out as writable:
sudo mkdir -p /etc/systemd/system/php$PHPVER-fpm.service.d
printf '[Service]\nReadWritePaths=/usr/share/fruitywifi\n' \
  | sudo tee /etc/systemd/system/php$PHPVER-fpm.service.d/fruitywifi.conf
sudo systemctl daemon-reload

# 11. Start + enable on boot
sudo systemctl enable php$PHPVER-fpm nginx
sudo systemctl restart php$PHPVER-fpm
sudo nginx -t && sudo systemctl restart nginx
```

> Deeper fix (not done here): FruityWiFi keeps mutable data under `/usr`
> (against the FHS). The clean long-term fix is to relocate module/config/log
> writes to `/var`, which would remove the need for the `ReadWritePaths`
> carve-out. The drop-in above is the pragmatic fix that keeps the rest of the
> php-fpm hardening intact.

## Installing modules

The Modules tab pulls its catalog (via **show**) from
`modules-FruityWifi.xml` and installs each module's zip from
`github.com/xtr4nge/module_<name>`. Installing writes into
`/usr/share/fruitywifi/www/modules/<name>/` as root (sudo), so after an
install the files are root-owned; harmless for reading, but
`chown -R fruitywifi:fruitywifi` them if a module needs to self-update.
Requires step 10 above, or installs will silently no-op.

## Verify

```bash
# login page executes (not a raw-PHP leak), then full login flow
curl -s http://127.0.0.1:8000/index.php | grep -q csrf_token && echo "PHP OK"
# socket should be owned by www-data
ls -l /var/run/fruitywifi-8000.sock
# FPM log should be free of warnings/deprecations on the dashboard
sudo tail -f /var/log/php$PHPVER-fpm.log
```

Web UI: `http://<host>:8000` / `https://<host>:8443`. Default login **admin / admin**.

## Security (read before field use)

- The app binds `0.0.0.0:8000/8443` — reachable from the whole LAN.
- PHP runs as `fruitywifi`, which has `NOPASSWD: ALL` (full root). This is
  inherent to how FruityWiFi drives privileged wireless tooling.
- Net effect: the web login is effectively remote root on the device.
  **Change `admin/admin` immediately** and consider firewalling the ports
  or binding to a management interface only:
  ```bash
  php -r 'echo password_hash("NEWPASS", PASSWORD_DEFAULT), "\n";'
  # put the hash in /usr/share/fruitywifi/www/users.php as $users["admin"]
  ```

## Attack radio (radio roles)

The onboard `wlan0` is the **management** link (ssh / web UI). A USB adapter is
the **attack** radio (e.g. an AWUS036ACS / RTL8812AU as `wlan1`). Keep attack use
off the management radio so bringing up an AP never drops your connection.

Mark the attack radio **permanently unmanaged** by NetworkManager so modules
(e.g. `mana`) can own it without a toggle dance:

```bash
printf '[keyfile]\nunmanaged-devices=interface-name:wlan1\n' \
  | sudo tee /etc/NetworkManager/conf.d/99-czananas-unmanaged.conf
sudo systemctl reload NetworkManager
nmcli -t -f DEVICE,STATE dev | grep '^wlan1'   # -> wlan1:unmanaged
```

Monitor-mode modules can take the same radio with
`sudo iw dev wlan1 set type monitor` (keeps the name) or
`sudo airmon-ng start wlan1` (creates `wlan1mon`). The `mana` module sets its
own AP interface in its options (`$mod_mana_iface`, default `wlan1`).

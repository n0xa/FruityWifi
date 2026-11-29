#!/bin/bash

# CONFIG
version="2.4.3"
# --------------------------------------------------------
# PHP version is auto-detected from the installed php-fpm
# package further below (works with PHP 8.x on current Debian).
# This value is only a fallback if detection fails.
# --------------------------------------------------------
php_version="8.2"
# --------------------------------------------------------
# Setup log path. default=/usr/share/fruitywifi/logs
# --------------------------------------------------------
fruitywifi_log_path="/usr/share/fruitywifi/logs"
# --------------------------------------------------------
# --------------------------------------------------------
# FruityWiFi set defaults [init.d]
# --------------------------------------------------------
fruitywifi_init_defaults="onboot"
# --------------------------------------------------------

find FruityWiFi -type d -exec chmod 755 {} \;
find FruityWiFi -type f -exec chmod 644 {} \;

root_path=`pwd`

mkdir tmp-install
cd tmp-install

apt-get update

echo "--------------------------------"
echo "Creates user fruitywifi"
echo "--------------------------------"
adduser --disabled-password --quiet --system --home /var/run/fruitywifi --no-create-home --gecos "FruityWiFi" --group fruitywifi
#usermod -a -G inet fruitywifi # *****ERROR?!***** REPLACED? REMOVED? COMMENT?

echo "[fruitywifi user has been created]"
echo

apt-get -y install gettext make intltool build-essential automake autoconf uuid uuid-dev dos2unix curl sudo unzip lsb-release tcpdump 
apt-get -y install python3-netifaces python3-pip python3-scapy
apt-get -y install git ntp

pip install netifaces

echo

if [ ! -f "/usr/sbin/dnsmasq" ]
then
    echo "--------------------------------"
    echo "Installing dnsmasq"
    echo "--------------------------------"
	
    # INSTALL DNSMASQ
    apt-get -y install dnsmasq
    
    echo "[dnsmasq setup completed]"

else
    echo "--------------------------------"
    echo "dnsmasq already installed"
    echo "--------------------------------"
    echo
fi

echo

if [ ! -f "/usr/sbin/hostapd" ]
then
    echo "--------------------------------"
    echo "Installing hostapd"
    echo "--------------------------------"

    # INSTALL HOSTAPD
    apt-get -y install hostapd
    
    echo "[hostapd setup completed]"

else
    echo "--------------------------------"
    echo "hostapd already installed"
    echo "--------------------------------"
    echo
fi

echo

if [ ! -f "/usr/sbin/airmon-ng" ] &&  [ ! -f "/usr/local/sbin/airmon-ng" ]
then
    echo "--------------------------------"
    echo "Installing aircrack-ng"
    echo "--------------------------------"

    # INSTALL AIRCRACK-NG
    apt-get -y install libssl-dev wireless-tools iw
    # DEPENDENCIES FROM AIRCRACK INSTALLER
    apt-get -y install build-essential autoconf automake libtool pkg-config libnl-3-dev libnl-genl-3-dev libssl-dev ethtool shtool rfkill zlib1g-dev libpcap-dev libsqlite3-dev libpcre3-dev libhwloc-dev libcmocka-dev
    apt-get -y install aircrack-ng
    
    #VERSION="aircrack-ng-1.6"
    #wget http://download.aircrack-ng.org/$VERSION.tar.gz
    #tar -zxvf $VERSION.tar.gz
    #cd $VERSION
    #autoreconf -i
    #./configure
    #make
    #make install
    #ldconfig
    ##ln -s /usr/local/sbin/airmon-ng /usr/sbin/airmon-ng
    ##ln -s /usr/local/sbin/airbase-ng /usr/sbin/airbase-ng
    cd ../
    
    echo "[aircrack-ng setup completed]"

else
    echo "--------------------------------"
    echo "aircrack-ng already installed"
    echo "--------------------------------"
    echo
fi

echo

# BACK TO ROOT-INSTALL FOLDER
cd $root_path

echo "--------------------------------"
echo "Installing Nginx"
echo "--------------------------------"

# NGINX INSTALL
apt-get -y install nginx
echo

# SSL
echo "--------------------------------"
echo "Create Nginx ssl certificate"
echo "--------------------------------"
cd $root_path
mkdir -p /etc/nginx/ssl
# -batch + -subj so this is non-interactive: a bare `openssl req` prompts for the
# DN and, when run unattended (no tty), fails to write a matching key/cert pair,
# which leaves nginx unable to load SSL ("key values mismatch").
openssl req -x509 -nodes -days 3650 -newkey rsa:2048 \
    -keyout /etc/nginx/ssl/nginx.key -out /etc/nginx/ssl/nginx.crt \
    -subj "/C=US/ST=NA/L=NA/O=FruityWiFi/CN=localhost" -batch

# REMOVE DEFAULT SITE
rm /etc/nginx/sites-enabled/default

# SETUP NGINX AND PHP5|PHP7
cp nginx-setup/nginx.conf /etc/nginx/


# INSTALL PHP GENERAL
apt-get -y install php-fpm php-curl php-cli php-xml php-soap

# Detect the PHP version actually installed by the php-fpm meta-package
# (replaces the old hard-coded "7.4"), so the FPM pool paths and service
# name match whatever the current Debian ships (8.2 on bookworm, 8.4 on trixie).
php_version=$(php -r 'echo PHP_MAJOR_VERSION.".".PHP_MINOR_VERSION;' 2>/dev/null)
if [ -z "$php_version" ] || [ ! -d "/etc/php/$php_version/fpm/pool.d" ]; then
    php_version=$(ls -1 /etc/php 2>/dev/null | grep -E '^[0-9]+\.[0-9]+$' | sort -V | tail -1)
fi
echo "[detected PHP version: $php_version]"

cp nginx-setup/FruityWiFi /etc/nginx/sites-enabled/
cp nginx-setup/fpm/8000.conf /etc/php/$php_version/fpm/pool.d/
cp nginx-setup/fpm/8443.conf /etc/php/$php_version/fpm/pool.d/

# On systemd (Kali/modern Debian) the php-fpm unit ships with
# ProtectSystem=full, which mounts /usr read-only for the service. The web UI
# needs to write under /usr/share/fruitywifi (enabling modules symlinks, logs),
# and sudo does NOT escape that mount namespace, so grant write access back with
# a service drop-in. (Tracked in #7: mutable data should ultimately move out of
# /usr entirely; this drop-in is the interim fix.)
#
# The packaged php-fpm unit also restricts socket address families to
# AF_INET/AF_INET6/AF_NETLINK/AF_UNIX. Raw-packet tools launched from the web UI
# (bettercap, mdk3, ... via sudo) need AF_PACKET for sniffing/injection, and sudo
# does not escape that restriction either, so add it back here (merged with the
# unit's base set). This widens the web server's sandbox deliberately -- it is
# the whole point of the tool -- and the fruitywifi user is already NOPASSWD:ALL.
if [ -d /run/systemd/system ]; then
    mkdir -p /etc/systemd/system/php$php_version-fpm.service.d
    cat > /etc/systemd/system/php$php_version-fpm.service.d/fruitywifi.conf <<EOF
[Service]
ReadWritePaths=/usr/share/fruitywifi
RestrictAddressFamilies=AF_PACKET
EOF
    systemctl daemon-reload
fi

# RESTART NGINX + PHP-FPM
/etc/init.d/nginx restart
/etc/init.d/php$php_version-fpm restart

echo "[nginx setup completed]"
echo

DIR="/usr/share/fruitywifi"
if [ -d "$DIR" ]; then
	echo "--------------------------------"
	echo "BACKUP CORE AND MODULES"
	echo "--------------------------------"
	cmd=`date +"%Y-%m-%d-%H-%M-%S"`
	mv $DIR fruitywifi.BAK.$cmd	
	echo
fi

echo "--------------------------------"
echo "Setup FruityWiFi"
echo "--------------------------------"
cd $root_path
echo

echo "--------------------------------"
echo "Config log path"
echo "--------------------------------"

EXEC="s,^\$log_path=.*,\$log_path=\""$fruitywifi_log_path"\";,g"
sed -i "$EXEC" FruityWiFi/www/config/config.php
EXEC="s,^log-facility=.*,log-facility="$fruitywifi_log_path"/dnsmasq.log,g"
sed -i "$EXEC" FruityWiFi/conf/dnsmasq.conf
EXEC="s,^dhcp-leasefile=.*,dhcp-leasefile="$fruitywifi_log_path"/dhcp.leases,g"
sed -i "$EXEC" FruityWiFi/conf/dnsmasq.conf
EXEC="s,^Defaults:fruitywifi logfile =.*,Defaults:fruitywifi logfile = "$fruitywifi_log_path"/sudo.log,g"
sed -i "$EXEC" sudo-setup/fruitywifi

echo "[logs setup completed]"
echo

echo "--------------------------------"
echo "Module toolchain (light backends only)"
echo "--------------------------------"
# Modules ship vendored under www/modules-available/ and are enabled from the
# web UI with a symlink (no per-module download at enable time). Here we install
# ONLY the small, low-memory backends, one package per apt transaction with a
# clean in between, so this step is safe on RAM-constrained boards (Pi Zero 2 W
# / Cardputer Zero class, ~512 MB).
#
# The heavy offensive toolkit -- bettercap, kismet, responder, ettercap,
# sslstrip, and especially metasploit-framework + beef-xss (~2 GB, ruby gem
# builds) -- is deliberately NOT installed here: pulling it all in one apt run
# OOM-kills a low-memory device. Install it on demand, one package at a time,
# with:  sudo ./install-tools.sh
cd $root_path

for pkg in nmap ngrep tcpdump dsniff tor openvpn autossh sshuttle macchanger net-tools wireless-tools iw wpasupplicant; do
    apt-get -y --no-install-recommends install "$pkg" || true
    apt-get clean
done

echo "[light backends installed; run ./install-tools.sh for the heavy toolkit]"
echo

echo "--------------------------------"
echo "Setup Sudo"
echo "--------------------------------"
cd $root_path
cp -a sudo-setup/fruitywifi /etc/sudoers.d/
chown root:root /etc/sudoers.d/fruitywifi

echo "[sudo setup completed]"
echo


cp -a FruityWiFi /usr/share/fruitywifi
#mkdir $fruitywifi_log_path
ln -s $fruitywifi_log_path /usr/share/fruitywifi/www/logs

# The web app runs as the fruitywifi service user, so it must own its tree --
# otherwise it can read but not write (enabling module symlinks, logs). cp -a
# above preserves whatever owned the source checkout (e.g. the cloning user),
# so set ownership explicitly here.
chown -R fruitywifi:fruitywifi /usr/share/fruitywifi

echo "--------------------------------"
echo "Set a random admin password"
echo "--------------------------------"
# Never ship a guessable default on a device whose web UI can run privileged
# commands (#2/#3). Generate a random admin password, store only its bcrypt
# hash in users.php, and print the plaintext once in the banner below. (An
# install that keeps admin/admin is also force-changed on first web login.)
FW_ADMIN_PASS=$(openssl rand -base64 18 | tr -dc 'A-Za-z0-9' | cut -c1-16)
FW_ADMIN_HASH=$(php -r 'echo password_hash($argv[1], PASSWORD_DEFAULT);' "$FW_ADMIN_PASS")
cat > /tmp/fw_setpass.php <<'PHP'
<?php
$path = $argv[1]; $hash = $argv[2];
$s = file_get_contents($path);
$s = preg_replace_callback(
    '/\$users\s*\[\s*["\']admin["\']\s*\]\s*=\s*["\'].*?["\']\s*;/',
    function ($m) use ($hash) { return '$users["admin"]=' . var_export($hash, true) . ';'; },
    $s, 1, $cnt);
if ($cnt > 0) { file_put_contents($path, $s); } else { fwrite(STDERR, "users.php pattern not found\n"); exit(1); }
PHP
if php /tmp/fw_setpass.php /usr/share/fruitywifi/www/users.php "$FW_ADMIN_HASH"; then
    chown fruitywifi:fruitywifi /usr/share/fruitywifi/www/users.php
    echo "[random admin password set]"
else
    echo "[WARNING: could not set random password; default admin/admin remains (will be force-changed at first login)]"
    FW_ADMIN_PASS="admin"
fi
rm -f /tmp/fw_setpass.php

echo

# START/STOP SERVICES
if [[ $fruitywifi_init_defaults == "onboot" ]]
then
	echo "--------------------------------"
	echo "START SERVICES"
	echo "--------------------------------"
	
	update-rc.d ssh defaults
	update-rc.d nginx defaults
	update-rc.d ntp defaults
	
	/etc/init.d/nginx restart
    update-rc.d php$php_version-fpm defaults
    /etc/init.d/php$php_version-fpm restart

fi

# WORKAROUNDs
ln -s /usr/sbin/ifconfig /usr/bin/ifconfig
#ln -s /usr/bin/python3 /usr/bin/python

# REPLACE IFACE TO ETHx WLANx
#sed -i 's/GRUB_CMDLINE_LINUX=""/GRUB_CMDLINE_LINUX="net.ifnames=0 biosdevname=0"/g' /etc/default/grub
#grub-mkconfig -o /boot/grub/grub.cfg

# Monitor Mode [rt2800usb]
# https://wiki.debian.org/rt2800usb


#apt-get -y remove ifplugd # *****RPI CONFLICT IF NOT REMOVED/UNINSTALLED?*****

FW_CERT_FP=$(openssl x509 -in /etc/nginx/ssl/nginx.crt -noout -fingerprint -sha256 2>/dev/null | sed 's/^.*=//')

echo
echo "---------------------------"
echo "WEB-INTERFACE"
echo "---------------------------"
echo "http://localhost:8000 [http]"
echo "https://localhost:8443 [https]"
echo "user: admin"
echo "pass: $FW_ADMIN_PASS"
echo
echo ">> WRITE DOWN the password above -- it is shown only once."
echo ">> https cert SHA-256 fingerprint (verify on first connect):"
echo "   $FW_CERT_FP"
echo
echo "ENJOY!"
echo ""

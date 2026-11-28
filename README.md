# FruityWiFi
###### Wireless network auditing tool http://www.fruitywifi.com/

## Important Note (Debian 11 Bullseye): 
Please use Use **Debian 11 Bullseye** based systems. The Installer has been updated for resolving issues with old version.
<br>
**Note**: Some modules will not work until they are upgraded to Python3
<br><br>

FruityWiFi is an open source tool to audit wireless networks. It allows the user to deploy advanced attacks by directly using the web interface or by sending messages to it. 

Initialy the application was created to be used with the Raspberry-Pi, but it can be installed on any Debian based system. 

![Status](http://www.fruitywifi.com/img/001.png)

A more flexible control panel. Now it is possible to use FruityWifi combining multiple networks and setups: 

Within the new options on the control panel we can change the AP mode between Hostapd or Airmon-ng allowing to use more chipsets like Realtek. 

It is possible customize each one of the network interfaces which allows the user to keep the current setup or change it completely.

![Config](http://www.fruitywifi.com/img/002.png)

FruityWifi is based on modules making it more flexible. A curated set of modules now ships **vendored inside this repository** under `FruityWiFi/www/modules-available/`. They are present but **disabled by default**; you enable or disable each one from the Modules page in the control panel, which simply symlinks it into the active `FruityWiFi/www/modules/` set (the same available/enabled split Debian uses for nginx sites). No per-module download happens at enable time — it works offline, in the field.

Within the bundled modules you can find URLsnarf, DNSspoof, Kismet, mdk3, ngrep, nmap, Squid3 and SSLstrip (code injection functionality), Captive Portal, AutoSSH, Meterpreter, Tcpdump, bettercap, Responder, Ettercap and more.

## Prerequisites

The installer pulls the whole runtime: nginx, php-fpm (PHP 8.x, auto-detected) with `php-curl`, `php-cli`, `php-xml` and `php-soap`, plus the wireless/AP stack (`hostapd`, `dnsmasq`, `aircrack-ng`, `wireless-tools`, `iw`) and the Python 3 tooling (`python3-scapy`, `python3-netifaces`).

The main installer also pulls the **light module backends** (`nmap`, `ngrep`, `tcpdump`, `dsniff`, `tor`, `openvpn`, `macchanger`, …) — small, low-memory packages installed one at a time.

The **heavy offensive toolkit** (`bettercap`, `kismet`, `responder`, `ettercap`, `sslstrip`, and especially **`metasploit-framework`** + **`beef-xss`**) is **not** installed by the main installer. Install it on demand with:

```sh
sudo ./install-tools.sh            # all missing backends, one package at a time
sudo ./install-tools.sh --heavy-only
```

> ⚠️ **RAM, not disk, is the constraint.** The heavy toolkit is ~2 GB and builds ruby gems; pulling it all in one `apt` run **OOM-kills a RAM-constrained board** (Cardputer Zero / Pi Zero 2 W class, ~512 MB) — it will swap-thrash and wedge. `install-tools.sh` installs one package per transaction with a clean in between and checks for swap first; add swap before running it on a small device:
>
> ```sh
> sudo fallocate -l 2G /swapfile && sudo chmod 600 /swapfile
> sudo mkswap /swapfile && sudo swapon /swapfile
> ```
>
> Several of these packages live in the **Kali** repositories (and `metasploit-framework`/`kismet`/`responder` ship on most Kali images already); on a plain Debian host the missing ones are skipped and those modules run without their backend.

## Install

Using the installation script all the required dependencies, scripts and setup can be installed.

On **Buster** based systems use: install-FruityWiFi.sh
<br><br>

### x86/x64 Version

- You need Debian (or based) installed (or a Live CD version) to use this script.
- Download the zip file from https://github.com/xtr4nge/FruityWifi/archive/master.zip
- Unzip the file and run **install-FruityWiFi.sh** (This script will install all the dependencies and setups)
- Done. 

Go to **http://localhost:8000** (for http) <br>
Go to **https://localhost:8443** (for https) 

user: admin<br>
pass: the random password the installer prints at the end (shown once).<br>
If you kept the default admin/admin, the first web login forces you to set a new password.
<br><br>

### Kali Linux Version

**Note**: The Kali Linux version has not been updated in long time. I will try to work on this as soon as I can. For the moment use the GitHub installer for avoiding issues.

FruityWiFi is now part of Kali Linux repositories.
- `apt-get install fruitywifi`
- `/etc/init.d/fruitywifi start`
- `/etc/init.d/php5-fpm start`

Go to **http://localhost:8000** (for http) <br>
Go to **https://localhost:8443** (for https) 

user: admin<br>
pass: the random password the installer prints at the end (shown once).<br>
If you kept the default admin/admin, the first web login forces you to set a new password.
<br>

Note: installing `fruitywifi` will install all modules. If you want to install only some modules, you can install  `fruitywifi-core` first and then each module, for example `fruitywifi-module-dnsspoof`. 
<br><br>

### ARM version (Raspberry Pi)

**Note**: The new installer has not been tested on Raspberry yet. I will try to work on this as soon as I can.

- You need a Raspbian, Pwnpi or Kali Linux version to use this script.
- Download the zip file from https://github.com/xtr4nge/FruityWifi/archive/master.zip
- Unzip the file and run **install-FruityWiFi.sh** (This script will install all the dependencies and setups)
- Done. 

Go to **http://localhost:8000** (for http) <br>
Go to **https://localhost:8443** (for https) 

user: admin<br>
pass: the random password the installer prints at the end (shown once).<br>
If you kept the default admin/admin, the first web login forces you to set a new password.
<br><br>

### More information
[Wiki](https://github.com/xtr4nge/FruityWifi/wiki)

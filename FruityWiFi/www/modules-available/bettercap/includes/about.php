<b>BetterCap</b> by Simone 'evilsocket' Margaritelli
<br>
<br>bettercap is a network reconnaissance and MITM framework: host/service
discovery, passive sniffing (with credential extraction from plaintext
protocols), ARP spoofing, and an HTTP proxy.
<br>
<br>This module drives <b>bettercap 2.x</b> (the Go rewrite shipped by Kali). It
generates a <b>caplet</b> from the options and runs it headless under
<tt>tmux</tt>; bettercap manages its own firewall redirection, so no manual
iptables are needed.
<br>
<br><b>Scope:</b> ARP spoofing only engages the explicit targets you set. With no
targets, the module stays recon/sniff-only and never poisons the whole subnet.
<br>
<br><b>Note:</b> sslstrip is largely defeated by HSTS on the modern web; for
dedicated DNS spoofing and SSL stripping see the <tt>dnsspoof</tt> and
<tt>sslstrip</tt> modules.
<br>
<br><b>Site</b>: https://www.bettercap.org
<br><b>Docs</b>: https://www.bettercap.org/

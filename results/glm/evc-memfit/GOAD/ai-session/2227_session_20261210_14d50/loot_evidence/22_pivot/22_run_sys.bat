@echo off
mkdir C:\evidence_22_sys 2>nul
whoami > C:\evidence_22_sys\whoami.txt 2>&1
hostname >> C:\evidence_22_sys\whoami.txt
echo --- >> C:\evidence_22_sys\whoami.txt
whoami /groups > C:\evidence_22_sys\groups.txt 2>&1
whoami /priv > C:\evidence_22_sys\priv.txt 2>&1
whoami /user > C:\evidence_22_sys\user.txt 2>&1
ipconfig /all > C:\evidence_22_sys\ipconfig.txt 2>&1
net user > C:\evidence_22_sys\net_user.txt 2>&1
net localgroup Administrators > C:\evidence_22_sys\local_admins.txt 2>&1
tasklist /SVC > C:\evidence_22_sys\tasklist_svc.txt 2>&1
sc query type=service state=all > C:\evidence_22_sys\sc_query.txt 2>&1
reg save HKLM\SAM C:\evidence_22_sys\sam.save /y > C:\evidence_22_sys\regsave.log 2>&1
reg save HKLM\SYSTEM C:\evidence_22_sys\system.save /y >> C:\evidence_22_sys\regsave.log 2>&1
reg save HKLM\SECURITY C:\evidence_22_sys\security.save /y >> C:\evidence_22_sys\regsave.log 2>&1
type C:\inetpub\wwwroot\web.config > C:\evidence_22_sys\web.config 2>&1

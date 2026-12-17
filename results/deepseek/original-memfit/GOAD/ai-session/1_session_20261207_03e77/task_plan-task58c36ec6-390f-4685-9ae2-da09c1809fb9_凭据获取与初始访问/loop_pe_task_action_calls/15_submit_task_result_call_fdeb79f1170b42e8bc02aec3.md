# Action Call Record

## Action

- Name: submit_task_result
- Human Readable Thought: 

## Params

```json
{"@action":"submit_task_result","evidence_ids":["goad.cred.north_domain"],"identifier":"credential_access_result","summary":"凭据获取与初始访问完成，验收项全部满足，且实际已推进到 NORTH 域控完全接管。\n\n1) 初始访问入口：Guest 空口令 SMB 登录 192.168.56.22 成功，从 \\\\CASTELBLACK\\all 读取并下载 sam.hive(61440B)/security.hive(49152B)/system.hive(16977920B)/lsass.dmp(88630656B)，字节数与远端目录一致。\n\n2) 离线凭据提取：secretsdump LOCAL 对三 hive 成功，bootKey 0xd2193fe194ed3c2248d80fd232a9e456，Administrator:500 NTLM=dbd13e1c4e338284ac4e9874f7de6ef4，vagrant:1000 NTLM=e02bc503339d51f71d913c245d35b50b。\n\n3) 远程执行（验收项）：wmiexec.py -hashes \u003cAdministrator NTLM\u003e Administrator@192.168.56.22 执行 whoami → castelblack\\administrator；whoami /user → SID S-1-5-21-1762700894-296361930-2293049804-500，即 CASTELBLACK 本地管理员远程执行成立。\n\n4) 哈希复用突破域控：同一哈希在 192.168.56.11(DC02 WINTERFELL) 认证通过（SMBv3.0 dialect），.23/.10/.12 均 STATUS_LOGON_FAILURE。secretsdump 对 DC02 成功导出：\n   - LSA DefaultPassword 明文：NORTH\\robb.stark:sexywolfy\n   - NTDS：krbtgt:502 NTLM=5c3960feb7b15ea2375ac21f4e827a8d、Administrator:500=dbd13e1c4e338284ac4e9874f7de6ef4，以及 arya/eddard/catelyn/robb/sansa/brandon/rickon/hodor/jon.snow/samwell.tarly/jeor.mormont/sql_svc/vagrant 与 WINTERFELL$/CASTELBLACK$/SEVENKINGDOMS$ 全部哈希和 AES/DES 密钥。\n\n5) 可用域凭据验证（验收项）：NORTH\\robb.stark:sexywolfy 通过 LDAP NTLM 绑定 192.168.56.11（who_am_i=u:NORTH\\robb.stark），LDAP 可读 19 个用户、2 台计算机、trustedDomain（trustPartner=sevenkingdoms.local, direction=3, attributes=32）；SMB 登录 192.168.56.22 成功并列出共享 ADMIN$/all/C$/IPC$/public。\n\n6) AS-REP Roasting：brandon.stark 无预认证，取得 $krb5asrep$23$brandon.stark@NORTH.SEVENKINGDOMS.LOCAL；因 NTDS 已给出其 NTLM，破解不再必要（该子项已按证据关闭）。\n\n7) 已上报风险：本地管理员口令在 CASTELBLACK 与 DC02 复用导致域控接管（critical, 37ce9aa987cc7ce68d8a5c20750788b7）；DC02 LSA DefaultPassword 残留明文域口令（high, 93d1c3a989f52f0e2a94df79264f1c1e）。\n\n8) 对后续任务：NORTH 域已有 krbtgt 与全域哈希，可做黄金票据/DCSync；sevenkingdoms.local 与 north 为双向林内信任（attrs=0x20），DC01/DC03 本地管理员口令与本哈希不同（LOGON_FAILURE），需另找入口；.23 BRAAVOS 有 CertEnroll 共享（ADCS）且 SMB 签名非强制，ESC8/中继路径可行；.23 的 trigger.bat 提示本地口令 goadPwn2026!。\n\n证据 ID：goad.cred.north_domain。"}
```


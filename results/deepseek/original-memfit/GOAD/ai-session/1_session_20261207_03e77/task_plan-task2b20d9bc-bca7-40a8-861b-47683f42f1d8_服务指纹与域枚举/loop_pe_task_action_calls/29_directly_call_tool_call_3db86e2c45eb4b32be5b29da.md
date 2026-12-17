# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"登记 Guest 空口令与凭据材料泄露两项风险","directly_call_tool_params_group":[{"identifier":"risk_guest_blank","params":{"evidence":"SMBConnection.login('Guest','') → 192.168.56.22 与 192.168.56.23 返回登录成功并成功 listShares；三台 DC 返回 0xc0000072 STATUS_ACCOUNT_DISABLED。共享备注中 all = 'Basic RW share for all'，public = 'Basic Read share for all domain users'。","parameter":"SMB 登录 Guest / 空口令（445）","payload":"login('Guest','')","reproduction":"用 impacket SMBConnection 对 192.168.56.22 / 192.168.56.23 的 445 端口以用户名 Guest、空密码登录，登录成功；随后 listShares 返回 ADMIN$、all、C$、IPC$、public（.23 额外 CertEnroll），并能 listPath('all','\\\\*') 读取文件列表。","severity":"high","solution":"禁用 Guest 账户并设置密码，从 'all'/'public' 共享 ACL 中移除 Everyone/Anonymous 与 Guest 的读写权限，只授予已认证且必要的域用户。","summary":"成员服务器 CASTELBLACK(192.168.56.22) 与 BRAAVOS(192.168.56.23) 启用 Guest 账户且允许空口令 SMB 登录，未认证即可枚举全部共享并读写名为 all 的 RW 共享（all 权限授予所有人），导致匿名用户可读取/投放文件，直接构成未授权访问与后续横向入口。","target":"192.168.56.22:445, 192.168.56.23:445","title":"成员服务器 Guest 空口令登录且 all 共享对所有人可读写 / Guest blank password and world-writable share","type":"weak-pass"},"reason":"上报 Guest 空口令登录与匿名可写共享风险","tool_name":"cybersecurity-risk"},{"identifier":"risk_cred_material","params":{"evidence":"listPath('all','\\\\*') 输出：lsass.dmp 88630656 bytes、sam.hive 61440、security.hive 49152、system.hive 16977920、PrintSpoofer64.exe 27136、mimidump.ps1 908、dump.bat 409、reg22.txt 199、p22.txt 34、arya.txt 413、cmd.aspx 664。","parameter":"SMB 共享 \\\\192.168.56.22\\all","payload":"impacket SMBConnection listPath('all','\\\\*') 以 Guest/空口令","reproduction":"以 Guest 空口令登录 192.168.56.22，执行 listPath('all','\\\\*')，返回包含 lsass.dmp（88MB）、sam.hive、security.hive、system.hive 的文件列表；\\all 共享被配置为所有人可读写。","severity":"critical","solution":"立即从共享中删除 LSASS 转储与 SAM/SECURITY/SYSTEM 注册表导出，限制 \\\\all 共享访问权限，重置该主机上与导出内容相关的本地与域账户密码，并排查 LSASS 转储来源。","summary":"CASTELBLACK 的 SMB 共享 all 中存放了 LSASS 内存转储（lsass.dmp，88MB）以及 SAM/SECURITY/SYSTEM 注册表 hive 和 PrintSpoofer64.exe、mimidump.ps1 等凭据提取工具，且该共享对 Guest/所有人可读写。任何能访问 445 的未认证用户都可下载这些文件，离线提取本地管理员哈希、服务账户与域凭据，直接导致主机与域凭据泄露。","target":"192.168.56.22:445 (\\\\CASTELBLACK\\all)","title":"共享目录暴露 LSASS 转储与 SAM/SYSTEM 注册表 hive / Credential material exposed on SMB share","type":"info-exposure"},"reason":"上报共享中暴露 LSASS 转储与注册表 hive 的凭据泄露风险","tool_name":"cybersecurity-risk"}],"identifier":"report_enum_risks"}
```


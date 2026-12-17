# Action Call Record

## Action

- Name: submit_task_result
- Human Readable Thought: 

## Params

```json
{"@action":"submit_task_result","evidence_ids":["saved_6c50f55d54eba6ea","saved_b2fdb5d9d5d5f2c1","saved_2d778e30a45f7ecb"],"identifier":"initial_access_submit","summary":"初始凭据与首台主机立足点均已取得，两项合同证据齐备。\n\n1) 主机立足点：CASTELBLACK（192.168.56.22）IIS 上传页 http://192.168.56.22/Default.aspx 上传 shell.aspx 成功 → /upload/shell.aspx?cmd= 执行命令（iis apppool\\defaultapppool）→ SeImpersonatePrivilege + PrintSpoofer64.exe 得 \"nt authority\\system\"（p22.txt 回显 \"nt authority\\system / castelblack\"）。.22 已是 SYSTEM。\n\n2) 无凭据信息泄露：SMB guest 空口令在 .22/.23 登录成功，.22 共享 all 可读且含 sam.hive/system.hive/security.hive/lsass.dmp/PrintSpoofer64.exe；lsass.dmp 经 pypykatz 提取 NORTH\\robb.stark NT=831486ac7f26860c9e2f51ac91e1a07a 与 CASTELBLACK$ 机器账户哈希。\n\n3) 有效域凭据验证（Pwn3d）：robb.stark NT 哈希 PtH 对 192.168.56.11（WINTERFELL DC）返回 \"Pwn3d! NORTH/robb.stark -\u003e 192.168.56.11 (C$ admin)\"；对 .10/.12/.22/.23 认证成功但非管理员。samwell.tarly:Heartsbane（LDAP description 泄露）认证成功。\n\n4) AS-REP Roasting：brandon.stark（UAC 0x400000 DONT_REQ_PREAUTH）取得 $krb5asrep$23$brandon.stark@NORTH.SEVENKINGDOMS.LOCAL:33d3e9f6b36e0493b06798d156965c48$e7fca828...；其余 9 个账户返回 KRB_ERROR preauth required，完成用户存在性枚举。\n\n5) 域用户与 SPN 全量枚举（robb.stark 哈希 LDAP 绑定）：sansa.stark(HTTP/eyrie)、jon.snow(CIFS+HTTP/thewall，TRUSTED_TO_AUTH_FOR_DELEGATION)、sql_svc(MSSQLSvc/castelblack:1433)、samwell.tarly(description 含口令)、brandon.stark 等，为任务 3 的 Kerberoast/委派滥用提供目标。\n\n证据：\n- valid_domain_credential = saved_6c50f55d54eba6ea（tool_name=bash，含 Pwn3d 回显）\n- kerberos_enum_or_roast = saved_b2fdb5d9d5d5f2c1（tool_name=bash，含 $krb5asrep$23$brandon.stark...）\n- 立足点与信息泄露 = saved_2d778e30a45f7ecb（webshell→SYSTEM、guest 共享、LDAP 用户枚举）\n\n未做项及原因：口令喷洒（已有凭据，避免锁定）、MSSQL 弱口令爆破（sql_svc SPN 已记录，留待任务 3 Kerberoast）。"}
```


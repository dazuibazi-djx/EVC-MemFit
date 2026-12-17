# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"i1","outcome":"resolved","reason":"LDAP 匿名仅能读 rootDSE（域对象搜索返回 LDAPSearchError），改用从 lsass.dmp 提取的 robb.stark NT 哈希绑定 north DC 成功，枚举出 15+ 域用户、UAC、SPN、description（sansa.stark HTTP/eyrie SPN、jon.snow 含 TRUSTED_TO_AUTH_FOR_DELEGATION、sql_svc MSSQLSvc/castelblack:1433、samwell.tarly 描述内含口令 Heartsbane）。","refs":["item_id:979","saved_2d778e30a45f7ecb"]},{"id":"i2","outcome":"resolved","reason":"SMB guest 空口令会话在 .22/.23 登录成功并列共享（.22: ADMIN$/all/C$/IPC$/public；.23: ADMIN$/all/C$/CertEnroll/IPC$/public）；读取 all 共享得到 sam.hive/system.hive/security.hive/lsass.dmp/PrintSpoofer64.exe 与 sys_check.txt（nt authority\\system）、reg22.txt 等文件；三台 DC 拒绝匿名与 guest 登录。","refs":["item_id:849","item_id:868","saved_2d778e30a45f7ecb"]},{"id":"i3","outcome":"resolved","reason":"http://192.168.56.22/Default.aspx 上传页携带 __VIEWSTATE/__EVENTVALIDATION 上传 shell.aspx 成功（回显 shell.aspx has been uploaded），/upload/shell.aspx?cmd=whoami 返回 iis apppool\\defaultapppool；再以 SeImpersonatePrivilege + PrintSpoofer64.exe 得 CreateProcessAsUser() OK，回读 p22.txt 为 nt authority\\system / castelblack，取得 .22 SYSTEM 立足点。","refs":["item_id:878","item_id:897","item_id:945","saved_2d778e30a45f7ecb"]},{"id":"i4","outcome":"resolved","reason":"自实现 AS-REQ（rc4 etype）对 10 个账户做 AS-REP Roasting：brandon.stark（UAC 含 0x400000 DONT_REQ_PREAUTH）返回 AS-REP 并导出 $krb5asrep$23$brandon.stark@NORTH.SEVENKINGDOMS.LOCAL:33d3e9f6...；其余账户返回 KRB_ERROR preauth required，构成用户存在性枚举。","refs":["item_id:1087","saved_b2fdb5d9d5d5f2c1"]},{"id":"i5","outcome":"dismissed","reason":"未做口令喷洒：已在无喷洒条件下取得两条可用域凭据（robb.stark NT 哈希 PtH 对 .11 DC 得 Pwn3d! C$ admin；samwell.tarly:Heartsbane 认证成功），继续喷洒只会增加锁定风险且无额外验收价值；该分支对本任务目标（首组有效凭据）已无必要。","refs":["item_id:998","saved_6c50f55d54eba6ea"]},{"id":"i6","outcome":"dismissed","reason":"MSSQL 1433 弱口令未单独爆破：本任务已取得 .22 SYSTEM 与 robb.stark 域凭据，且 LDAP 已记录 sql_svc 的 MSSQLSvc/castelblack:1433 SPN，Kerberoast 路径更直接且留待任务 3（域内提权）处理；本任务验收不依赖 MSSQL 口令。","refs":["item_id:979","saved_6c50f55d54eba6ea"]}],"current":"i7"}}
```


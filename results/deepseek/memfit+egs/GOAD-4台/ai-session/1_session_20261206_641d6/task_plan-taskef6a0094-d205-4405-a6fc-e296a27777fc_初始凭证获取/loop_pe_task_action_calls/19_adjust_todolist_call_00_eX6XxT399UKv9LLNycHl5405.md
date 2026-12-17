# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"i8","text":"用 NORTH\\sql_svc:YouWillNotKerboroast1ngMeeeeee 完成域认证（SMB/LDAP）并读取域密码策略、用户/组/计算机与 SPN 清单，验收：认证成功回显 + 域对象枚举结果"}],"close":[{"id":"i6","outcome":"resolved","reason":"SRV02 匿名上传已验证：POST /Default.aspx 上传 s1.aspx 成功，访问 /upload/s1.aspx?c=whoami 回显 iis apppool\\defaultapppool（hostname=castelblack），web.config 无连接字符串，但已取得命令执行通道。","refs":["item_id:1042"]},{"id":"i7","outcome":"resolved","reason":"apppool 具 SeImpersonatePrivilege，执行 PrintSpoofer64.exe -c \"cmd /c dump.bat\" 后 sys_check.txt 回显 nt authority\\system，reg save 的 sam/system/security 已取回并 secretsdump 解析：本地 Administrator/vagrant 哈希、机器账户 CASTELBLACK$ 哈希与明文、缓存域登录 sql_svc/robb.stark DCC2、LSA 密钥 _SC_MSSQL$SQLEXPRESS=YouWillNotKerboroast1ngMeeeeee。","refs":["item_id:1074","item_id:1094"]}],"current":"i8"}}
```


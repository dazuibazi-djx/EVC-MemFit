# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"i1","text":"LDAP 匿名/空凭据查询三台 DC（rootDSE + 域对象），尝试枚举用户/组/委派信息"},{"id":"i2","text":"SMB 匿名/空会话共享枚举 5 台主机，收集可读共享与文件泄露"},{"id":"i3","text":"探测 .22/.23 IIS 上传页（/Default.aspx）与目录/文件泄露，尝试上传 webshell 取得首个立足点"},{"id":"i4","text":"Kerberos 用户枚举 + AS-REP Roasting（impacket 实现，产出 $krb5asrep$ 票据）"},{"id":"i5","text":"域口令喷洒/弱口令尝试（LDAP/SMB/WinRM，小规模避免锁定）"},{"id":"i6","text":"MSSQL 1433 弱口令/匿名探测（.22/.23）"},{"id":"i7","text":"保存有效凭据证据（Pwn3d 回显或 hash）并 submit_task_result"}],"current":"i1"}}
```


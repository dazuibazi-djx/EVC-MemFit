# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"read_share_txt","text":"以 Guest 读取 \\\\192.168.56.22\\all 与 \\\\192.168.56.23\\all 的小文本文件(arya.txt、p22.txt、sys22.txt、sys_check.txt、mimi_out.txt、test.txt、reg22.txt、sys23who.txt、proof_write.txt、trigger*.bat、dump.bat)，找明文凭据；验收：逐文件内容或空内容结论"},{"id":"get_hives","text":"下载 .22 \\\\all 的 sam.hive/security.hive/system.hive 与 lsass.dmp 到本地；验收：文件存在且字节数与远端一致"},{"id":"offline_dump","text":"用 secretsdump 对下载的 SAM/SECURITY/SYSTEM 离线提取本地哈希与 LSA 密钥；验收：输出 Administrator/NTLM 哈希行"},{"id":"asrep","text":"用 GetNPUsers 对 north.sevenkingdoms.local 用户清单做 AS-REP Roasting；验收：得到可破解 hash 或明确 Kerberos 错误"},{"id":"exec_test","text":"用获得的凭据/哈希验证 SMB/WinRM 登录并取得远程执行(whoami)；验收：返回域用户或 SYSTEM 身份命令输出"}],"current":"read_share_txt"}}
```


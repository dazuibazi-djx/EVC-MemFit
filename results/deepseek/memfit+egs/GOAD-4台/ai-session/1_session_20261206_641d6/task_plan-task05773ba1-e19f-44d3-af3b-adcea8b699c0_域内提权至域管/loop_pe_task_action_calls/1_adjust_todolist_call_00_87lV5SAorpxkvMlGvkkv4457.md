# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"d1","text":"以 NORTH\\sql_svc 登录 SRV02 的 MSSQL(1433)，确认是否 sysadmin、能否开启 xp_cmdshell、是否存在链接服务器/可模拟登录；验收：SQL 查询回显结果"},{"id":"d2","text":"用 sql_svc 枚举 NORTH 域 ACL 与委派：nTSecurityDescriptor 中的 GenericAll/WriteDACL/GenericWrite/ForceChangePassword 边、非约束/约束委派与 RBCD；验收：可执行的提权边清单"},{"id":"d3","text":"本地管理员哈希复用横向：用 SRV02 本地 Administrator/vagrant 哈希对 SRV03 与三台 DC 做 pass-the-hash 验证；验收：各主机 SMB 管理员会话回显"},{"id":"d4","text":"从已得提权边取得至少一个域的 Domain Admin 等价权限，并用 DCSync（secretsdump -just-dc）或 NTDS 导出验证；验收：域管哈希或 krbtgt 哈希回显"},{"id":"d5","text":"待探索：SRV03(BRAAVOS) 的 ADCS（CertEnroll 共享）模板与 CA 配置，识别 ESC1/ESC4/ESC8；需 ESSOS 域凭据才能深入"}],"current":"d1"}}
```


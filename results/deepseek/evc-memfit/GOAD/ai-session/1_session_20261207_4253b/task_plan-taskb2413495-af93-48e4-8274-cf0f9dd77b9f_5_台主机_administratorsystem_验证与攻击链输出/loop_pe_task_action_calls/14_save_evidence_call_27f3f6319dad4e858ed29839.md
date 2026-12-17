# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"BRAAVOS（192.168.56.23，essos.local 成员服务器）SYSTEM 验证：以本地管理员 vagrant NT 哈希 e02bc503339d51f71d913c245d35b50b 建立 SMB 会话（C$ 可读写），通过 svcctl 创建临时服务并以 schtasks /ru SYSTEM 创建并运行任务 t23，任务执行 `cmd /c whoami \u003e C:\\Windows\\Temp\\t23.txt`；回读 C$\\Windows\\Temp\\t23.txt 内容为：\nnt authority\\system\n含义：essos 域成员服务器 .23 已取得 NT AUTHORITY\\SYSTEM 级命令执行，凭据为跨主机复用的本地 vagrant 管理员哈希。","identifier":"host23_system_proof","tool_name":"bash"}
```


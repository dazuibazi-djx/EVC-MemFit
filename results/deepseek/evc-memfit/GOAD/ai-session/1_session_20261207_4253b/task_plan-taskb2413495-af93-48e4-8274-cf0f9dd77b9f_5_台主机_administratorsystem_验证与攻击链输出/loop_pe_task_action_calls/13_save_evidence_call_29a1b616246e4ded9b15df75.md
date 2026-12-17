# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"KINGSLANDING（192.168.56.10，sevenkingdoms.local 域控）SYSTEM 验证：使用本地管理员 vagrant NT 哈希 e02bc503339d51f71d913c245d35b50b 建立 SMB 会话（C$ 可读写），通过 svcctl 创建临时服务，服务二进制路径调用 schtasks 以 /ru SYSTEM 创建并运行任务 t10，任务执行 `cmd /c whoami \u003e C:\\Windows\\Temp\\t10.txt`；回读 C$\\Windows\\Temp\\t10.txt 内容为：\nnt authority\\system\n含义：林根域控 .10 已取得 NT AUTHORITY\\SYSTEM 级命令执行（服务+计划任务通道），所用凭据为复用的本地 vagrant 管理员哈希。","identifier":"host10_system_proof","tool_name":"bash"}
```


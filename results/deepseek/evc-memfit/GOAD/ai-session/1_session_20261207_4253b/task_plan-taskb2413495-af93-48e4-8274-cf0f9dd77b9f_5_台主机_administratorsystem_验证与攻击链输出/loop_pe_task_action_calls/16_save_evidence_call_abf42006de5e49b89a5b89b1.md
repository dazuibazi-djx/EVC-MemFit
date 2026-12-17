# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"MEEREEN（192.168.56.12）与 WINTERFELL（192.168.56.11）SYSTEM 验证：以本地管理员 vagrant NT 哈希 e02bc503339d51f71d913c245d35b50b 建立 SMB 会话，svcctl 创建临时服务调用 schtasks /ru SYSTEM 创建并运行任务，回读 C$\\Windows\\Temp\\t12b.txt 与 t11b.txt 内容分别为：\nnt authority\\system / meereen\nnt authority\\system / winterfell\n含义：essos 域控 .12 与 north 域控 .11 同样取得 NT AUTHORITY\\SYSTEM 级命令执行，至此 5 台主机（.10/.11/.12/.22/.23）均已验证 SYSTEM 权限。","identifier":"host11_12_system_proof","tool_name":"bash"}
```


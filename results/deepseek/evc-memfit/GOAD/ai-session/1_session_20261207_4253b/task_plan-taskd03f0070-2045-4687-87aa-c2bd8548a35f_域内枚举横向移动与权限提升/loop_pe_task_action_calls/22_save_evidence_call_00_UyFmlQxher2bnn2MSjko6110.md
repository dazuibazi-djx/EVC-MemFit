# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"域内提权到域管等价（WINTERFELL DC 192.168.56.11）：以 robb.stark NT 哈希建立管理员 SMB 会话，启用 RemoteRegistry 读取 DC 注册表 SAM，得到域管理员账户哈希 Administrator:500:aad3b435b51404eeaad3b435b51404ee:dbd13e1c4e338284ac4e9874f7de6ef4:::（bootKey=82ee58af282f7f45a0884477f1b4c952）。用该 Administrator NT 哈希 PtH 验证：Pwn3d! NORTH/Administrator -\u003e 192.168.56.11 (C$ admin)、Pwn3d! NORTH/Administrator -\u003e 192.168.56.22 (C$ admin)，对 .10/.12/.23 认证成功但非本地管理员。含义：已从普通域用户 robb.stark 提升到可用域管理员 Administrator 哈希状态，北境域控 .11 与成员服务器 .22 完全可控，为后续 DCSync/krbtgt 提取奠定基础。","identifier":"escalation_path_admin_hash","tool_name":"bash"}
```


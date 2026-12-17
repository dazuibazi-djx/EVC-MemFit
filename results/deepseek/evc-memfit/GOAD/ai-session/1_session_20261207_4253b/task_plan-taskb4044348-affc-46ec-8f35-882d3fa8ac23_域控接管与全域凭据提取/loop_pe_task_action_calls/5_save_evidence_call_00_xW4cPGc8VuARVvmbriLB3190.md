# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"WINTERFELL DC（192.168.56.11）本地 SAM 导出（以 NORTH\\Administrator NT 哈希 PtH 登录后 RemoteRegistry 读取，bootKey=82ee58af282f7f45a0884477f1b4c952）：\nAdministrator:500:aad3b435b51404eeaad3b435b51404ee:dbd13e1c4e338284ac4e9874f7de6ef4:::\nGuest:501:aad3b435b51404eeaad3b435b51404ee:31d6cfe0d16ae931b73c59d7e0c089c0:::\nDefaultAccount:503:aad3b435b51404eeaad3b435b51404ee:31d6cfe0d16ae931b73c59d7e0c089c0:::\n含义：域控本地 Administrator（即域 Administrator 账户）NT 哈希 dbd13e1c4e338284ac4e9874f7de6ef4 可由 DCSync 与 SAM 两条独立途径复现，且该哈希经 PtH 已验证可管理 192.168.56.11 与 192.168.56.22。","identifier":"domain_admin_hash_sam","tool_name":"bash"}
```


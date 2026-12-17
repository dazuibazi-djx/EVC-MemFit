# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"有效域凭据（robb.stark NT 哈希）验证：来源为 CASTELBLACK(.22) 上 guest 可读共享 all 中的 lsass.dmp，pypykatz 解析得 NORTH\\robb.stark NT=831486ac7f26860c9e2f51ac91e1a07a；用 bash + impacket SMBConnection PtH 登录测试 5 台主机，192.168.56.11（WINTERFELL DC）返回 Pwn3d! NORTH/robb.stark -\u003e 192.168.56.11 (C$ admin)，即该凭据对北境域控具备本地管理员（C$ 读写）权限；其余 .10/.12/.22/.23 认证成功但非管理员。同时 samwell.tarly 的明文口令 Heartsbane（来自 LDAP description 字段）认证成功但无管理员权限。含义：已取得可复用的域凭据（robb.stark NTLM），且域控 .11 已可管理，具备后续 DCSync/域内提权起点。","identifier":"valid_domain_credential_robb_stark","tool_name":"bash"}
```


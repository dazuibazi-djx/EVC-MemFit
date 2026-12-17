# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"north 域特权组枚举（bash + impacket LDAP，robb.stark NT 哈希绑定 192.168.56.11，base dc=north,dc=sevenkingdoms,dc=local）：\n- GROUP Domain Admins members=2：CN=eddard.stark,CN=Users,DC=north,DC=sevenkingdoms,DC=local 与 CN=Administrator,CN=Users,DC=north,DC=sevenkingdoms,DC=local\n- （前次同源枚举补充）Administrators 本地组 7 项：robb.stark、catelyn.stark、eddard.stark、Enterprise Admins、Domain Admins、vagrant、Administrator\n含义：北境域管理员组仅 eddard.stark 与内置 Administrator；robb.stark 只是 DC 本地 Administrators 成员，因此\"DC 本地管理员 → 域管等价\"需通过读取 DC 注册表 SAM 获取 Administrator 哈希实现（已在本 attempt 完成）。","identifier":"domain_admins_group_attempt6","tool_name":"bash"}
```


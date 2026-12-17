# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"north 域特权组与委派枚举（bash + impacket LDAP，使用 robb.stark NT 哈希绑定 192.168.56.11，base dc=north,dc=sevenkingdoms,dc=local）：\n- GROUP Domain Admins members=2：CN=eddard.stark,CN=Users,DC=north,... 与 CN=Administrator,CN=Users,DC=north,...（域管理员组当前成员为 eddard.stark 与 Administrator）\n- GROUP Administrators members=7：robb.stark、catelyn.stark、eddard.stark、Enterprise Admins、Domain Admins、vagrant、Administrator\n- GROUP Remote Desktop Users members=1：CN=Stark\n- 用户委派标志：jon.snow uac=16843264 含 TRUSTED_TO_AUTH_FOR_DELEGATION 且 SPN=CIFS/thewall、HTTP/thewall；sansa.stark SPN=HTTP/eyrie；sql_svc SPN=MSSQLSvc/castelblack:1433；brandon.stark uac=4260352 含 DONT_REQ_PREAUTH；eddard.stark/catelyn.stark/robb.stark/vagrant/Administrator adminCount=1。\n含义：robb.stark 属 DC 本地 Administrators（非 Domain Admins），Domain Admins 仅 eddard.stark 与 Administrator；jon.snow 具备协议转换委派（可作 S4U 滥用候选）；这些构成从本地管理员向 Domain Admins 提升的路径依据。","identifier":"domain_admins_group_enum","tool_name":"bash"}
```


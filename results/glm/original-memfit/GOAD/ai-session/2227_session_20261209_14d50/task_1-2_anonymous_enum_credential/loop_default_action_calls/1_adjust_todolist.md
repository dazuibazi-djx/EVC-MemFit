# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"init_anon_enum_cred_todos","next_movements":[{"content":"用 impacket-GetNPUsers 对 192.168.56.10 (SEVENKINGDOMS) 执行 AS-REP Roasting,无凭据下用 -usersfile,收集 $krb5asrep$ 哈希","id":"asrep_roast_dc10","op":"add"},{"content":"用 impacket-GetNPUsers 对 192.168.56.11 (NORTH) 执行 AS-REP Roasting","id":"asrep_roast_dc11","op":"add"},{"content":"用 impacket-GetNPUsers 对 192.168.56.12 (ESSOS) 执行 AS-REP Roasting","id":"asrep_roast_dc12","op":"add"},{"content":"用 ldap3 对 192.168.56.10 (389) 做用户枚举 (objectClass=user),构建 users.txt 给 AS-REP 用","id":"ldap_user_enum_dc10","op":"add"},{"content":"用 ldap3 对 192.168.56.11 (389) 做用户枚举","id":"ldap_user_enum_dc11","op":"add"},{"content":"用 ldap3 对 192.168.56.12 (389) 做用户枚举","id":"ldap_user_enum_dc12","op":"add"},{"content":"用 impacket SMBConnection 用 GOAD 默认凭据 (administrator/vagrant/password123) 尝试 192.168.56.22/23 登录,失败则记录负向证据","id":"smb_22_23_default_cred","op":"add"},{"content":"用 impacket-ticket / evil-winrm 备选路径确认 22/23 凭据;5985 已确认 405 可达","id":"winrm_22_23_default_cred","op":"add"},{"content":"对 192.168.56.22/23 抓取 /Default.aspx 与目录 (upload, files, aspnet_client),验证上传接口并尝试上传 webshell","id":"iis_default_aspx_probe","op":"add"}],"server_name":"task_1-2"}
```


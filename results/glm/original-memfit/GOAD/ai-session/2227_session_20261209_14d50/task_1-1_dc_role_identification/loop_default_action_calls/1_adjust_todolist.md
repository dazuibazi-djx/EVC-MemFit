# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"init_dc_role_todos","next_movements":[{"content":"对 192.168.56.10 执行 LDAP 根域 DSE 查询与 DNS SRV (_ldap._tcp.dc._msdcs) 查询确认 DC 角色并获取域 DNS 名","id":"dc_role_10_ldap_dns","op":"add"},{"content":"对 192.168.56.11 通过 LDAP/Kerberos/GC 组合确认 DC 角色并提取域 SID","id":"dc_role_11_ldap_gc","op":"add"},{"content":"对 192.168.56.12 通过 LDAP/Kerberos/GC/DNS 组合确认 DC 角色并提取域 SID","id":"dc_role_12_ldap_gc","op":"add"},{"content":"对 192.168.56.22/23 执行 SMB NetBIOS 命名查询 (nmblookup/rpcclient) 获取主机名与域信息","id":"smb_enum_22_23","op":"add"},{"content":"对全部 5 台主机的 5985 WinRM 在无凭据下测试握手确认协议可达性","id":"winrm_5985_probe","op":"add"},{"content":"验证 192.168.56.1 仅开放 53 (DNS) 为基础设施角色不作为攻击目标","id":"infra_192_168_56_1","op":"add"}],"server_name":""}
```


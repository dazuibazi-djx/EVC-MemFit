# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"replan_after_dig_failures","next_movements":[{"id":"probe_domain_name_via_dns","op":"delete"},{"content":"用 ldapsearch -x -H ldap://192.168.56.12 -b \"\" -s base + 读取 rootDSE,提取 defaultNamingContext 与 forestFunctionality","id":"ldap_dse_query_dc12","op":"add"},{"content":"用 ldapsearch -x -H ldap://192.168.56.11 -b \"\" -s base + 读取 rootDSE 验证 DC 角色与域 DNS 名","id":"ldap_dse_query_dc11","op":"add"},{"content":"用 smbclient -N -L //IP 与 rpcclient -N -U '' IP 探测 192.168.56.10/11/12 匿名会话是否允许,获取 NetBIOS 域名","id":"smb_anonymous_null_session_10_11_12","op":"add"},{"content":"用 nmap/impacket 对 192.168.56.12:88 探测 AS-REQ 响应,提取服务端 realm 字段确认域 DNS 名","id":"kerberos_asreq_domain_realm_probe","op":"add"}],"server_name":""}
```


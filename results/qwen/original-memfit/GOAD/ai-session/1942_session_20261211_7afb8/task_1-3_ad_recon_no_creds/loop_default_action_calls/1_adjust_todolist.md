# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"todo_1_3_creds_aware_setup","next_movements":[{"content":"对 .10/.11/.12 域控做 AS-REP Roasting 预检（impacket-GetNPUsers 准备）","id":"kerberos_asrep_precheck","op":"add"},{"content":"对 5 主机做 SMB null session + RPC enum4linux 收集 SID/用户/共享","id":"smb_rpc_null_session","op":"add"},{"content":"用 ldap3 anonymous bind 抓 rootDSE + 域结构 (sAMAccountName/OU/Group)","id":"ldap_anonymous_rootdse_objects","op":"add"},{"content":"对 .10/.11/.12 域控 88 端口用 kerbrute 字典枚举域用户","id":"kerbrute_userenum_88","op":"add"},{"content":"对 .10/.22/.23 80 端口做 HTTP 目录枚举与指纹识别","id":"web_80_443_crawl","op":"add"},{"content":"对 7 主机做 dig axfr 区域传送探测（已识别 3 域）","id":"dns_axfr_attempt","op":"add"}],"server_name":""}
```


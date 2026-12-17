# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"wrap_1_4_with_smb_neg_evidence","next_movements":[{"id":"capture_winrm_ntlmssp_type2","op":"done"},{"id":"validate_cred_on_dc_3protocols","op":"done"},{"id":"impacket_getuserspns_kerberoast","op":"done"},{"id":"fix_ntlmssp_type1_construction","op":"done"},{"content":"用 impacket smbclient 走 .22/.23 PWNED 会话做 NETLOGON\\lsarpc authenticated RPC 拉 DnsDomainName/Sid,或换 LSA over TCP 直接看 hLsarOpenPolicy2 返回结构(DCERPC 默认允许域内用户读 LSA,无需 admin)","op":"add"}],"server_name":"192.168.56.0/24 AD靶场"}
```


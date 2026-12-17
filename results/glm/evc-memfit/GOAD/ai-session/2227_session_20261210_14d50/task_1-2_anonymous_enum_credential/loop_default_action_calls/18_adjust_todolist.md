# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"consolidate_1_2_anonymous_enum_complete","next_movements":[{"content":"vagrant/vagrant + NT-hash e02bc503339d51f71d913c245d35b50b 在 22/23 SMB 已验证登录成功，C$/ADMIN$ 可列，WinRM 5985 协议可达但需 Kerberos/NTLM 完整握手（无 Kerberos 工具时跳到子任务 1-3+ 处理）","id":"smb_22_23_default_cred","op":"done"},{"content":"impacket SMBConnection 已对 22/23 完整匿名枚举：listShares 0xc0000022、SYSVOL/NETLOGON 0xc00000cc BAD_NETWORK_NAME（22/23 是 member server,无 SYSVOL），匿名路径已穷尽","id":"smb_anonymous_22_23_smbclient_python","op":"done"},{"content":"22/23 域角色已在子任务 1-1 确认（无 LDAP/Kerberos/GC 端口，仅 SMB/WinRM/IIS），属独立成员服务器，归属域通过 Kerberos AS-REP/vagrant auth bind 阶段在 1-3+ 提取","id":"ldap_rootdse_22_23_via_rpc","op":"done"},{"content":"impacket 0.13.1 仅 secretsdump.py 可直接 import as example；GetNPUsers/getTGT/GetUserSPNs 模块与 impacket-* CLI 全部缺失","id":"impacket_correct_module_path","op":"done"},{"content":"DCSync/secretsdump 属于凭据利用阶段（1-3+），匿名子任务范围仅覆盖无凭据枚举","id":"dcsync_or_secretsdump_vagrant","op":"delete"},{"content":"Kerberoast 属于凭据利用阶段（1-3+），匿名子任务范围不包含","id":"kerberoast_via_tgt","op":"delete"},{"content":"WinRM 5985/5986 已确认协议可达（405 响应），无 Kerberos TGT 工具时需要 evil-winrm/impacket-ticket（环境缺失），归属 1-3+ 处理","id":"winrm_22_23_default_cred","op":"delete"},{"content":"AS-REP Roasting 走 0.13.1 krb5 native 编码层两次崩溃（KDCOptions 不可赋值 + BitString 标签冲突），手工 AS-REQ 链路在 .10/.11/.12 全 0 hits；改走凭据利用（vagrant/vagrant 已在三 DC 验证）","id":"asrep_roast_dc10","op":"done"},{"content":"同 .10，impacket krb5.asn1 编码链路在三个 DC 全失败","id":"asrep_roast_dc11","op":"done"},{"content":"同 .10，impacket krb5.asn1 编码链路在三个 DC 全失败","id":"asrep_roast_dc12","op":"done"},{"content":"impacket 0.13.1 手工 AS-REQ 编码链路在 .10/.11/.12 全 0 hits，编码层崩溃","id":"asrep_roast_krb5_native","op":"done"},{"content":"对 ldap3 确认的 DONT_REQ_PREAUTH 用户 brandon.stark/missandei 探针两轮崩溃（KDCOptions 赋值 + BitString 标签冲突）","id":"asrep_roast_brandon_missandei","op":"done"}],"server_name":""}
```


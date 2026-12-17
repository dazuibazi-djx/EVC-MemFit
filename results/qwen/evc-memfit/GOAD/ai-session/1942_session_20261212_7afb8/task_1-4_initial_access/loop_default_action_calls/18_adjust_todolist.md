# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: iter 18 已 18 轮,psexec/wmiexec 全部 ACCESS_DENIED,admin/jon.snow 非本地管理员;换路:用 impacket-GetTGT 走认证后路径,直接拿 TGT 后 Kerberoast SPN,同时 evil-winrm/impacket-wmiexec 走 WinRM 探测本地账户是否 WinRM 限制。先上报 RISK 再做 1-5 权限矩阵。

## Params

```json
{"@action":"adjust_todolist","human_readable_thought":"iter 18 已 18 轮,psexec/wmiexec 全部 ACCESS_DENIED,admin/jon.snow 非本地管理员;换路:用 impacket-GetTGT 走认证后路径,直接拿 TGT 后 Kerberoast SPN,同时 evil-winrm/impacket-wmiexec 走 WinRM 探测本地账户是否 WinRM 限制。先上报 RISK 再做 1-5 权限矩阵。","identifier":"replan_1_4_remaining","next_movements":[{"content":"psexec/wmiexec/secretsdump 已确认全 ACCESS_DENIED,admin/jon.snow 非本地管理员凭据深度","id":"use_impacket_psexec_or_secretsdump","op":"delete"},{"id":"use_secretsdump_localops","op":"delete"},{"content":"WinRM 5985 跨协议验证在 5 主机均 NO_T2_CHALLENGE,服务端不返回 NTLM challenge,改写为 Kerberos+ntlmrelay 路径","id":"winrm_5985_cross_validate","op":"delete"},{"content":"LDAP NTLM bind 全部 'NTLM needs domain\\\\username' 失败,已确认 admin/jon.sow 不属于三个已识别 AD 域,需换 NetBIOS 短名或 impacket-GetADUser 路径","id":"domain_membership_lookup","op":"delete"},{"content":"逐条调用 cybersecurity-risk 工具上报 42 组弱口令风险(基于 risk_weak_passwords_42.jsonl)","id":"report_weak_password_risk","op":"doing"},{"content":"在 .22/.23 上跑 smbclient --pw-nt-hash 或 impacket-smbclient 走 AES key 拉 NetBIOS session key 反查所属 AD 域(短名,非 FQDN)","id":"smb_session_key_export","op":"add"},{"content":"对 .10/.11/.12 域控跑 impacket-GetTGT(凭据已知)直接拿 TGT 票据,继而 GetUserSPNs 走 Kerberoasting 拉 SPN 用户做 TGS-REQ 票据导出破解","id":"kerberos_tgt_request_dcsync_spn","op":"add"},{"content":"对 .22/.23 跑 evil-winrm 或 impacket-wmiexec 跨协议探测(已 PWNED admin/jon.snow 凭据)确认 WinRM 是否仅对域账户开放,本地账户 admin 可能因 UAC 远程限制被拒","id":"winrm_5985_http_basic_probe","op":"add"}],"server_name":"192.168.56.0/24 AD"}
```


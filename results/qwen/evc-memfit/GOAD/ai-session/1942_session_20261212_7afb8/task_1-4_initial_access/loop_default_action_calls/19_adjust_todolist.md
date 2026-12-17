# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"task_1_4_close_remaining_items","next_movements":[{"content":"逐条调用 cybersecurity-risk 工具上报 42 组弱口令风险(基于 risk_weak_passwords_42.jsonl)","id":"report_weak_password_risk","op":"doing"},{"content":"直接调用 cybersecurity-risk 工具逐条上报 42 组弱口令风险(基于 risk_weak_passwords_42.jsonl),不要只写 JSONL 落档","id":"call_cybersecurity_risk_directly","op":"doing"},{"content":"在 .22/.23 上跑 smbclient --pw-nt-hash 或 impacket-smbclient 走 AES key 拉 NetBIOS session key 反查所属 AD 域(短名,非 FQDN)","id":"smb_session_key_export","op":"doing"},{"content":"对 .10/.11/.12 域控跑 impacket-GetTGT(凭据已知)直接拿 TGT 票据,继而 GetUserSPNs 走 Kerberoasting 拉 SPN 用户做 TGS-REQ 票据导出破解","id":"kerberos_tgt_request_dcsync_spn","op":"doing"},{"content":"对 .22/.23 跑 evil-winrm 或 impacket-wmiexec 跨协议探测(已 PWNED admin/jon.snow 凭据)确认 WinRM 是否仅对域账户开放,本地账户 admin 可能因 UAC 远程限制被拒","id":"winrm_5985_http_basic_probe","op":"doing"}]}
```


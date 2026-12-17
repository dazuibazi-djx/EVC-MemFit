# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"5s, 上报 .22 admin 6 口令","directly_call_identifier":"report_weak_password_br22_admin","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"password","payload":"admin:Password123 / admin:Welcome1 / admin:Passw0rd / admin:Winter2019 / admin:Targaryen2019 / admin:vagrant","severity":"high","summary":"域成员主机 CASTELBLACK (192.168.56.22, Windows 10 / Server 2019 Build 17763) 的 SMB 445 服务允许使用任意 6 个常见弱口令（Password123/Welcome1/Passw0rd/Winter2019/Targaryen2019/vagrant）登录本地账户 admin。impacket.SMBConnection.login 全部返回 PWNED 成功会话并能列出 serverName/ServerOS，但 listShares 报 STATUS_ACCESS_DENIED 0xc0000022，psexec/wmiexec 同样 ACCESS_DENIED，说明该账户在 SMB 协议层可认证但非本地管理员。风险在于：弱口令可登录 SMB 暴露枚举接口；同账户在多协议（WinRM/RDP）需进一步验证；同一口令字典对 5 台主机 .22/.23 复测命中 42 组 PWNED 凭据，admin/jon.snow/tyrion.lannister 等多个账户可被同一口令登录，构成横向风险入口。","target":"192.168.56.22:445","title":"SMB 弱口令 / Weak SMB credentials on CASTELBLACK (192.168.56.22) account admin","type":"weak-pass"},"next_movements":[{"id":"call_cybersecurity_risk_directly","op":"doing"},{"id":"report_weak_password_risk","op":"doing"}],"server_name":"cybersecurity-risk"}
```


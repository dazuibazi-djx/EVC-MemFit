# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 上报 .23 jon.snow 6 口令","directly_call_identifier":"report_weak_pw_br23_jon_snow","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"password","payload":"jon.snow:Password123 / jon.snow:Welcome1 / jon.snow:Passw0rd / jon.snow:Winter2019 / jon.snow:Targaryen2019 / jon.snow:vagrant","severity":"high","summary":"域成员主机 BRAAVOS (192.168.56.23, Windows 10 / Server 2016 Build 14393) 的 SMB 445 服务允许使用任意 6 个常见弱口令登录域账户 jon.snow。impacket.SMBConnection.login 全部返回 PWNED 成功会话；listShares/psexec/wmiexec 报 STATUS_ACCESS_DENIED 0xc0000022，账户在 SMB 协议层可认证但非本地管理员。该账户在 Game of Thrones 主题域内具有高曝光度，可能在 sevenkingdoms.local/north.sevenkingdoms.local 域内具有较高权限，需进一步做 WinRM/RDP/LDAP 跨协议与跨主机验证。","target":"192.168.56.23:445","title":"SMB 弱口令 / Weak SMB credentials on BRAAVOS (192.168.56.23) account jon.snow","type":"weak-pass"},"identifier":"report_weak_pw_br23_jon_snow","next_movements":[{"id":"call_cybersecurity_risk_directly","op":"doing"},{"id":"report_weak_password_risk","op":"doing"}],"server_name":"ayida"}
```


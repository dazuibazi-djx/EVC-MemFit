# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 上报 .23 tyrion.lannister 6 口令 (5/42)","directly_call_identifier":"report_weak_pw_br23_tyrion","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"password","payload":"tyrion.lannister:Password123 / tyrion.lannister:Welcome1 / tyrion.lannister:Passw0rd / tyrion.lannister:Winter2019 / tyrion.lannister:Targaryen2019 / tyrion.lannister:vagrant","severity":"high","summary":"域成员主机 BRAAVOS (192.168.56.23, Windows 10 / Server 2016 Build 14393) 的 SMB 445 服务允许使用任意 6 个常见弱口令（Password123/Welcome1/Passw0rd/Winter2019/Targaryen2019/vagrant）登录域账户 tyrion.lannister。impacket.SMBConnection.login 全部返回 PWNED 成功会话；listShares/psexec/wmiexec 报 STATUS_ACCESS_DENIED 0xc0000022，账户在 SMB 协议层可认证但非本地管理员。该账户为 Game of Thrones 主题域用户，在 .22/.23 两台机器上同时 PWNED，构成跨主机横向入口。需进一步做 WinRM/RDP/LDAP 跨协议与跨主机验证。","target":"192.168.56.23:445","title":"SMB 弱口令 / Weak SMB credentials on BRAAVOS (192.168.56.23) account tyrion.lannister","type":"weak-pass"}}
```


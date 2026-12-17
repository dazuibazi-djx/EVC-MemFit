# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"登记本地管理员口令复用与 LSA 明文口令两项风险","directly_call_tool_params_group":[{"identifier":"risk_admin_reuse","params":{"evidence":"wmiexec.py -hashes aad3b435b51404eeaad3b435b51404ee:dbd13e1c4e338284ac4e9874f7de6ef4 Administrator@192.168.56.22 → castelblack\\administrator；同一哈希对 192.168.56.11 认证成功（SMBv3.0 dialect used）并 secretsdump 输出 NTDS 的 krbtgt:502 5c3960feb7b15ea2375ac21f4e827a8d。","parameter":"本地 Administrator 账户口令（SAM 哈希）","payload":"secretsdump.py -hashes aad3b435b51404eeaad3b435b51404ee:dbd13e1c4e338284ac4e9874f7de6ef4 Administrator@192.168.56.11","reproduction":"从 CASTELBLACK 共享取得 SAM/SYSTEM hive 离线提取 Administrator NTLM；用该哈希对 DC02 192.168.56.11 执行 wmiexec/secretsdump，认证成功并导出域内全部哈希（含 krbtgt），证明两主机本地管理员口令相同。","severity":"critical","solution":"为每台主机配置唯一本地管理员口令（LAPS），禁止本地管理员跨主机复用；将域控管理员口令与成员服务器本地口令分离，并重置已泄露的本地 Administrator 与 krbtgt。","summary":"成员服务器 CASTELBLACK(192.168.56.22) 与域控 WINTERFELL(192.168.56.11) 的本地 Administrator 账户使用同一口令（NTLM dbd13e1c4e338284ac4e9874f7de6ef4）。攻击者从 CASTELBLACK 获取本地管理员哈希后直接横向登录域控并 DCSync 导出 krbtgt 与全部域账号哈希，形成从成员服务器到域控的完整提权链。","target":"192.168.56.22, 192.168.56.11","title":"本地管理员口令在成员服务器与域控间复用导致域控接管 / Local admin password reuse leads to DC compromise","type":"weak-pass"},"reason":"上报本地管理员口令复用导致域控被接管的风险","tool_name":"cybersecurity-risk"},{"identifier":"risk_lsa_plaintext","params":{"evidence":"secretsdump 在 DC02 的 LSA Secrets 输出：'[*] DefaultPassword' 后紧跟 'NORTH\\robb.stark:sexywolfy'；同一口令经 LDAP NTLM 绑定 NORTH\\robb.stark 验证成功（who_am_i=u:NORTH\\robb.stark）。","parameter":"HKLM\\SECURITY 中的 LSA Secret DefaultPassword","payload":"secretsdump.py -hashes \u003cAdministrator NTLM\u003e Administrator@192.168.56.11","reproduction":"在 DC02 以本地管理员哈希运行 secretsdump，读取 LSA Secrets 区段，DefaultPassword 条目直接给出 NORTH\\robb.stark 的明文口令 sexywolfy；用该口令对 192.168.56.11 做 LDAP NTLM 绑定成功。","severity":"high","solution":"清理注册表 LSA Secrets 中的 DefaultPassword 残留（移除 winlogon 自动登录配置），改为服务账户托管；强制域用户使用强口令并定期轮换。","summary":"域控 WINTERFELL(192.168.56.11) 的 LSA Secrets 中保留了 DefaultPassword 明文条目，直接暴露域账号 NORTH\\robb.stark 的口令 sexywolfy。任何获得该主机管理员权限的攻击者可直接读取明文口令并以该域用户身份登录 LDAP/SMB，无需破解哈希。","target":"192.168.56.11","title":"LSA Secrets 残留明文域口令 / Plaintext domain password in LSA DefaultPassword","type":"info-exposure"},"reason":"上报 LSA DefaultPassword 明文域口令泄露风险","tool_name":"cybersecurity-risk"}],"identifier":"report_cred_risks"}
```


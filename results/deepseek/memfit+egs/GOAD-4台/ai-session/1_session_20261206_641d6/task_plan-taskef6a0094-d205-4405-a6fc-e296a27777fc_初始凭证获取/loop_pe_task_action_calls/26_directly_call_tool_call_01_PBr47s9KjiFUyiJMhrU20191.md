# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"GetUserSPNs.py 'NORTH.SEVENKINGDOMS.LOCAL/sql_svc:...' -dc-ip 192.168.56.11 -request 输出 3 条 $krb5tgs$23$ 哈希（sansa.stark、jon.snow、sql_svc），并显示 jon.snow 配置了 constrained delegation。","parameter":"servicePrincipalName (HTTP/eyrie、CIFS/thewall、HTTP/thewall、MSSQLSvc/castelblack)","payload":"GetUserSPNs.py -request 获取 RC4-HMAC (etype 23) 服务工据","reproduction":"以任意已认证域用户（本例 NORTH\\sql_svc）执行 GetUserSPNs.py -request，即可为所有带 SPN 的账户申请 etype 23 服务工据并离线破解，无需目标账户交互。","severity":"middle","solution":"将服务账户改用 gMSA（自动 120 字符随机口令），禁止用户账户设置 SPN；强制 AES 加密并禁用 RC4（msDS-SupportedEncryptionTypes），监控大量 TGS 请求（4769）。","summary":"NORTH 域中 sansa.stark、jon.snow、sql_svc 均注册了 SPN，任意已认证用户可为它们申请 RC4-HMAC 服务工据并离线破解；其中 jon.snow 还配置了 constrained delegation，口令一旦破解即可借助 S4U 代表任意用户访问下游服务，存在横向到高权限的风险。","target":"192.168.56.11","title":"可 Kerberoast 的服务账户与受限委派配置 / Kerberoastable SPN Accounts and Constrained Delegation","type":"weak-pass"},"identifier":"risk_kerberoastable_spn"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"secretsdump.py -sam sam.hive -system system.hive -security security.hive LOCAL 输出：[*] _SC_MSSQL$SQLEXPRESS / (Unknown User):YouWillNotKerboroast1ngMeeeeee；随后 NORTH\\sql_svc:YouWillNotKerboroast1ngMeeeeee 对 DC02 192.168.56.11 的 SMB 登录与 LDAP bind 均成功。","parameter":"HKLM\\SECURITY LSA Secret _SC_MSSQL$SQLEXPRESS","payload":"reg save HKLM\\SECURITY security.hive /y (以 SYSTEM 身份) + secretsdump 离线解析","reproduction":"1) SRV02 上以 SYSTEM 执行 reg save HKLM\\SAM|SYSTEM|SECURITY 到 C:\\shares\\all；2) 经 SMB guest 取回 hive；3) secretsdump.py LOCAL 解析得到 LSA 密钥 _SC_MSSQL$SQLEXPRESS 明文口令；4) 用该口令以 NORTH\\sql_svc 对 DC02 做 SMB/LDAP 认证均成功。","severity":"high","solution":"MSSQL 服务改用组托管服务账户（gMSA）或虚拟账户，避免 LSA 中以可逆方式存储服务口令；定期轮换服务账户口令；限制本地管理员权限与 SeDebug/SeBackup 权限，启用 Credential Guard。","summary":"SRV02 CASTELBLACK 的 LSA 密钥以可解密形式保存 MSSQL 服务账户口令（_SC_MSSQL$SQLEXPRESS = YouWillNotKerboroast1ngMeeeeee），任何取得本机 SYSTEM 权限的攻击者可直接读取并用于域内认证（已实测 NORTH\\sql_svc 登录 DC02 成功），构成从单机提权到域内横向的直接凭据泄露。","target":"192.168.56.22","title":"MSSQL 服务账户口令以明文存于 LSA 密钥 / Plaintext Service Account Password in LSA Secrets","type":"info-exposure"},"identifier":"risk_lsa_mssql_password"}
```


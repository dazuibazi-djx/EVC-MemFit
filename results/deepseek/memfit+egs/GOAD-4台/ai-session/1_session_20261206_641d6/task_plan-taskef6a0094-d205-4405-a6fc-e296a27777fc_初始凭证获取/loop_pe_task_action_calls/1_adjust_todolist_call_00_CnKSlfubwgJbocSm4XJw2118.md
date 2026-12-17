# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"i1","text":"破解 brandon.stark 的 $krb5asrep$23$ 哈希（hashcat/john 或自写 RC4+MD4 校验脚本），验收：得到明文口令并用该口令成功申请 TGT"},{"id":"i2","text":"用 brandon.stark 凭证完成一次域认证（SMB 或 LDAP 回显），验收：认证成功回显（如 SMB 会话建立 + 共享/目录列表）"},{"id":"i3","text":"用有效凭证执行 Kerberoasting（GetUserSPNs）枚举 SPN 账户并尝试破解，验收：得到至少一个 SPN 账户 TGS 哈希或破解结果"},{"id":"i4","text":"读取域密码策略（minPwdLength/lockoutThreshold 等），为后续密码喷洒确定安全阈值，验收：三个域的密码策略参数落档"},{"id":"i5","text":"如 AS-REP 破解失败，改用基于已枚举用户的低强度密码喷洒（先读策略、控制次数）；验收：获得可用凭证或明确排除结论"}],"current":"i1"}}
```


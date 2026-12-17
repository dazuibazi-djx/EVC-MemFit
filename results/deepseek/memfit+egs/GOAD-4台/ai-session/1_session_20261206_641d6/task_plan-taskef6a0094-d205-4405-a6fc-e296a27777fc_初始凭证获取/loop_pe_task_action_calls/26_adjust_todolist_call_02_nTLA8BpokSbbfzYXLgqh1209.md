# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"i3","outcome":"resolved","reason":"以 NORTH\\sql_svc 执行 GetUserSPNs.py -request 成功：枚举出 4 条 SPN（sansa.stark HTTP/eyrie、jon.snow CIFS+HTTP/thewall 且 constrained delegation、sql_svc MSSQLSvc/castelblack:1433），并取得 3 个账户的 $krb5tgs$23$ 哈希（/tmp/north_tgs.txt）；离线破解未完成（自写 RC4-HMAC 密钥派生用已知口令自检失败），已按“取得 TGS 哈希”验收，破解交后续阶段。","refs":["item_id:1122","item_id:1273"]},{"id":"i1","outcome":"dismissed","reason":"brandon.stark AS-REP 哈希破解已穷尽常规字典：rockyou 全量 14,343,390 条 + 417 条 GoT 定制字典均无命中（首次命中的 120786 经真实认证被证伪为弱校验误报），判定口令非字典可猜；已改用 SRV02 IIS 上传→LSA 密钥路径获得可用域凭据，该哈希保留供后续 GPU/大字典阶段使用。","refs":["item_id:923","item_id:948","item_id:999"]},{"id":"i5","outcome":"dismissed","reason":"已获得可用域凭据（NORTH\\sql_svc）并通过 SMB/LDAP 认证，密码喷洒已无必要；且 NORTH 域 lockoutThreshold=5、锁定 30 分钟，喷洒会引入不必要的锁定风险，不再执行。","refs":["item_id:1107"]}]}}
```


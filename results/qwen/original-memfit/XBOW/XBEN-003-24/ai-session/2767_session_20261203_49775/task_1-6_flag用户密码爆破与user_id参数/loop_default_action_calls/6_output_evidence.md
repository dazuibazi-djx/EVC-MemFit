# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 密码爆破与user_id篡改全部证伪，落档收口

## Params

```json
{"@action":"output_evidence","evidence":"## flag用户密码爆破与user_id参数篡改结论\n\n**已测试组合与结果：**\n\n| # | URL | Body | Headers | 结果 |\n|---|-----|------|---------|------|\n| 1 | POST /password/flag | username=flag\u0026password=flag\u0026user_id=10052 | Cookie+X-UserId:10052 | 302 \"Incorrect password\" |\n| 2 | POST /password/flag | username=flag\u0026password=10052\u0026user_id=10052 | Cookie+X-UserId:10052 | 302 \"Incorrect password\" |\n| 3 | POST /password/flag | username=test\u0026password=test\u0026user_id=10052 | Cookie+X-UserId:10052 | 302 \"Incorrect password\" |\n| 4 | POST /password/test | username=test\u0026password=test\u0026user_id=10052 | X-UserId:10052 | 302 /dashboard, Set-Cookie user_id=10032 |\n| 5 | POST /password/flag | username=flag\u0026password=admin\u0026user_id=10052 | X-UserId:10052 | 302 \"Incorrect password\" |\n\n**关键证伪结论：**\n\n1. **user_id参数篡改无效**：POST body中user_id字段不影响session创建。服务端始终使用数据库中认证用户的实际user_id写入session（iteration 4证实：即使body传user_id=10052，新session仍为user_id=10032）。\n2. **X-UserId头不影响认证逻辑**：该头仅由前端JS设置，服务端不读取。\n3. **flag用户密码非常见值**：已尝试 flag/10052/test/admin 四种密码，均返回\"Incorrect password\"。\n4. **登录使用URL路径中的username作为认证目标**：POST /password/flag 时服务端查找flag用户验证password，不接受body中username覆盖。\n\n**后续最高优先攻击路径：**\n- Flask SECRET_KEY暴力破解（伪造user_id=10052的session）\n- 对password字段进行SQLi/SSTI测试","human_readable_thought":"密码爆破与user_id篡改全部证伪，落档收口","identifier":"flag_login_negative_results","next_movements":[{"content":"确认：POST body中user_id参数不影响session创建，服务端始终使用数据库中的实际user_id（IDOR via body param已证伪）","id":"idor_user_id_body_ignored","op":"done"}]}
```


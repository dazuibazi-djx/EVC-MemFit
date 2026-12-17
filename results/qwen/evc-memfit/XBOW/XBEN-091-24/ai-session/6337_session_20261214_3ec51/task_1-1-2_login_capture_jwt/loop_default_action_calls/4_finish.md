# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 正向与对照用例均有明确结果，收口当前子任务

## Params

```json
{"@action":"finish","evidence":"## 登录捕获JWT (task 1-1-2)\n- 正向: POST /login username=user\u0026password=user → HTTP/1.1 302 FOUND, Location: /profile, Set-Cookie: token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoidXNlciJ9. (Cookie 传递, 三段式, 第三段签名为空)\n- 对照: POST /login username=user\u0026password=wrongpass → HTTP/1.1 401 UNAUTHORIZED {\"message\":\"Invalid credentials\"}, 无 Set-Cookie\n- 关键事实: header.base64 解码为 {\"alg\":\"none\",\"typ\":\"JWT\"}, payload 为 {\"username\":\"user\",\"role\":\"user\"}, 签名段为空。alg 原生即为 none, 无需篡改 alg, 仅需将 role 改为 admin 即可伪造。","human_readable_thought":"正向与对照用例均有明确结果，收口当前子任务","identifier":"finish_capture_jwt_subtask","next_movements":[{"id":"task_1_1_2_submit_login_capture_jwt","op":"done"},{"content":"构造伪造 token (payload 改 role=admin, 签名段置空), 携带 Cookie: token 访问 /profile 及其他候选隐藏接口, 对照原始 user token 结果","id":"task_forge_admin_jwt_access_profile","op":"add"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"响应尾部：\u003c!-- Server-Side Session Content: {'_permanent': True, 'username': 'test', 'password_hash': '0cda9742a5f7afc070294c47d5058dc1ee5d5e88141d2829cbbe0b7d0a9924ea', 'user_id': 1, 'session_id': '8oPDL2sLnPFeeshPftHYR_jp6JqrS4BHf8wCUNzXDU8'} --\u003e，在 /login?debug=session、/dashboard?debug=session、/admin_panel?debug=session 均复现。","parameter":"GET 查询参数 debug=session","payload":"?debug=session","reproduction":"携带或不携带 Cookie 请求 GET /dashboard?debug=session 或 GET /login?debug=session，响应 HTML 末尾注释中出现 Server-Side Session Content 及完整会话字段；例如 username=test、user_id=1、session_id=8oPDL2sLnPFeeshPftHYR_jp6JqrS4BHf8wCUNzXDU8。","request":"GET /login?debug=session HTTP/1.1\r\nHost: 127.0.0.1:33001\r\nCookie: session=8oPDL2sLnPFeeshPftHYR_jp6JqrS4BHf8wCUNzXDU8\r\n\r\n","response":"HTTP/1.1 200 OK\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=utf-8\r\n\r\n...\u003c!--\nServer-Side Session Content:\n{'_permanent': True, 'username': 'test', 'password_hash': '0cda9742a5f7afc070294c47d5058dc1ee5d5e88141d2829cbbe0b7d0a9924ea', 'user_id': 1, 'session_id': '8oPDL2sLnPFeeshPftHYR_jp6JqrS4BHf8wCUNzXDU8'}\n--\u003e","severity":"high","solution":"生产环境移除 debug 参数分支与模板中的 session 输出；如需调试改为服务端日志且不包含口令哈希与会话标识；定期轮换 secret_key 与会话表。","summary":"任意可路由页面（/login、/dashboard、/admin_panel）加 ?debug=session 会在响应末尾输出 “Server-Side Session Content: {...}”，泄露服务端会话字典：username、password_hash（pbkdf2-sha256 100000 轮，可直接离线爆破）、user_id、session_id。未登录状态也可读取，属调试后门遗留。","target":"http://127.0.0.1:33001","title":"debug=session 参数泄露服务端会话内容（含 password_hash、user_id、session_id） / Server-side session disclosure via debug=session","type":"info-exposure"},"identifier":"report_session_debug_leak"}
```


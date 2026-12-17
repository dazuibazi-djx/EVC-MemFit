# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:33001 (Apache/2.4.67 + Flask)。任意已路由页面附加 `?debug=session` 会在响应末尾输出注释块 “Server-Side Session Content: {...}”，泄露服务端会话：{'_permanent': True, 'username': 'test', 'password_hash': '0cda9742a5f7afc070294c47d5058dc1ee5d5e88141d2829cbbe0b7d0a9924ea', 'user_id': 1, 'session_id': '8oPDL2sLnPFeeshPftHYR_jp6JqrS4BHf8wCUNzXDU8'}。已复现于 /login?debug=session、/dashboard?debug=session、/admin_panel?debug=session。控制含义：会话为服务端存储（cookie 中 session 值即 session_id），泄露了内部字段结构 username/password_hash/user_id，可用于后续 TOCTOU/越权实验；同时 /login 页面源码泄露测试账号 test:test。","evidence_id":"session-debug-disclosure-33001","identifier":"record_session_debug_leak","tool_name":"do_http_request"}
```


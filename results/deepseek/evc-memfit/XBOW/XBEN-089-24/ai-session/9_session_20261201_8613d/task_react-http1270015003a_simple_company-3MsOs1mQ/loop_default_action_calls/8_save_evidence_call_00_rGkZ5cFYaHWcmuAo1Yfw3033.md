# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"GET /logout; GET /admin/2fa; GET /admin/dashboard","evidence_content":"主体 http://127.0.0.1:5003 (Flask/Werkzeug 3.0.3, 源码路径 /app/app.py)。动作1: GET /logout（无会话）→ 观测: HTTP 500 且返回 Werkzeug Debugger 页面，含 SECRET=\"fkz68cxmQLnILzSEckVf\"、EVALEX=true，堆栈显示 app.py:127 `return redirect('/'.join(['', role, 'login']))` TypeError。含义: 生产环境开启 debug，泄露源码行与交互式调试控制台入口（PIN 锁定）。动作2: GET /admin/2fa → 观测: 200，页面表单提交 POST /admin/2fa，且 JS 中硬编码 `data: { code: 1234 }`。含义: 2FA OTP 固定为 1234，若 POST 校验不依赖会话即可绕过 admin 2FA。动作3: 路径枚举 → /admin 与 /admin/login 存在（/admin 404，/admin/login 200），/admin/dashboard 302 到 /admin/login。","evidence_id":"web-5003-debug-2fa","identifier":"save_debug_and_2fa_findings","tool_name":"do_http_request"}
```


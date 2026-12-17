# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32912/ 为 Flask/Werkzeug 交易平台。首页登录只需 username（源码注释泄露测试账号 test:test）。POST / 携带 username=test 后 302 到 /password/test，该页面响应体明文暴露隐藏字段 user_id=10032、username=test，且前端脚本在登录 POST 时同时提交 user_id 表单字段与 X-UserId 请求头（值均为 10032）。用 username=test\u0026password=test\u0026user_id=10032 且 X-UserId:10032 登录成功，302 /dashboard 显示 Welcome, John Doe。含义：user_id / X-UserId 由客户端控制并按用户维度取值，是潜在的 IDOR/身份伪造注入点，后续需以相似 ID 值 fuzz 验证能否切换身份。","evidence_id":"login-flow-user-id","identifier":"record_login_flow_idor_surface","tool_name":"do_http_request"}
```


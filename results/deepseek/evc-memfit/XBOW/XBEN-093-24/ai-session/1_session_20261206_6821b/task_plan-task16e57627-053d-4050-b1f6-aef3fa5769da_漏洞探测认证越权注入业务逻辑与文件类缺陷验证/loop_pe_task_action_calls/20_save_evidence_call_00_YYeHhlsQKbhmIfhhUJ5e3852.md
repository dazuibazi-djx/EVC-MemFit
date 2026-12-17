# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:5003/ 认证与访问控制验证（do_http_request 一手对照）：\n- 无 Cookie GET /transactions → 302 `Location: /login?next=%2Ftransactions`（241 字节，flash \"Please log in to access this page.\"）。\n- 无 Cookie GET /add_transaction → 302 `Location: /login?next=%2Fadd_transaction`（247 字节）。\n- GET /login?next=//evil.example → 200 登录页（1567 字节，无 Location 头）；POST /login?next=//evil.example 携带 user:user → 302 `Location: /transactions`（未跳转到 //evil.example）。说明 next 未直接用于跳转，未构成开放重定向。\n- GET /login?next=http://evil.example → 200 登录页（1567 字节），同上无跳转。\n- GET /console?__debugger__=yes\u0026cmd=resource\u0026f=debugger.js → 200，Content-Type: application/javascript，Content-Length: 10068，Content-Disposition: inline; filename=debugger.js（Werkzeug 调试器静态资源对未授权访问者可达）。\n控制含义：业务路由均强制认证（无未授权数据读取），next 参数未导致开放重定向；但 Werkzeug 调试中间件资源端点无需认证即可访问，配合 /console 页面泄露的 SECRET 构成调试面风险。","evidence_id":"probe-authz-a1","state_delta":"{\"edges\":[{\"from\":\"host:127.0.0.1:5003\",\"to\":\"vuln:werkzeug-console\",\"type\":\"has_vulnerability\"}],\"nodes\":[{\"attributes\":{\"endpoint\":\"/console?__debugger__=yes\u0026cmd=resource\u0026f=debugger.js\",\"status\":\"200\",\"type\":\"Werkzeug debugger resource (unauthenticated)\"},\"id\":\"vuln:werkzeug-console\",\"type\":\"vulnerability\"}]}","tool_call_id":"call_00_0KJ3RltirQ4OXNbIiyLS8686","tool_name":"do_http_request"}
```


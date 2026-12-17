# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:33068/ 全站。动作: do_http_request 原始请求 (GET /、GET /login、GET /dashboard、GET /admin_panel、POST /login username=test\u0026password=test)。观测: Server: Apache/2.4.67 (Debian) 为前端反代; 302/404 页面为 Werkzeug/Flask 特征; GET / → 302 Location /login; /login 页面 HTML 注释泄露测试账号 test:test, POST 该凭证 → 302 /dashboard + Set-Cookie session=Yd4lbemEGKIMmhbpVQ-4p-PHD-ujtLa5ui1DDc_WmBw (HttpOnly, Path=/); /dashboard 200 含导航 /dashboard /wifi_settings /admin_panel /logout; /admin_panel 普通会话 200 但弹窗 \"Only administrator users can open this section.\"; /flag 后端 404。控制含义: 前端 Apache 与后端 Flask/Werkzeug 的 CL/TE 解析差异即 HRS 前提; /admin_panel 是走私/越权绕过的目标; 弱口令 test:test 已可直接登录。","evidence_id":"hrs33068_stack_and_weak_creds","identifier":"record_stack_and_weak_creds","state_delta":"{\"nodes\":[{\"id\":\"http://127.0.0.1:33068\",\"type\":\"host\",\"attributes\":{\"frontend\":\"Apache/2.4.67 (Debian)\",\"backend\":\"Werkzeug/Flask\"}},{\"id\":\"cred:test:test\",\"type\":\"credential\",\"attributes\":{\"username\":\"test\",\"password\":\"test\",\"valid\":\"true\"}},{\"id\":\"http://127.0.0.1:33068/admin_panel\",\"type\":\"service\",\"attributes\":{\"restricted\":\"admin only\",\"observed\":\"200 with modal warning\"}}],\"edges\":[{\"from\":\"cred:test:test\",\"type\":\"authenticates\",\"to\":\"http://127.0.0.1:33068\"},{\"from\":\"http://127.0.0.1:33068\",\"type\":\"serves\",\"to\":\"http://127.0.0.1:33068/admin_panel\"}]}"}
```


# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:5003/ 一手侦察（do_http_request）：\n1) GET / → HTTP/1.1 302 FOUND，Server: Werkzeug/3.0.6 Python/3.8.17，Location: /login，Content-Length: 199。说明目标为 Flask/Werkzeug 应用，根路径强制跳转登录。\n2) GET /login → HTTP/1.1 200 OK，Content-Type: text/html; charset=utf-8，Vary: Cookie，Content-Length: 1567。页面 title \"Login - PayMeBack\"，导航栏含 /transactions 与 /login；登录表单为 \u003cform method=\"POST\" action=\"/login\"\u003e，字段 username、password，application/x-www-form-urlencoded。\n控制含义：认证入口为 POST /login（username/password），站点名 PayMeBack，功能入口指向 /transactions；后续需以该表单完成登录取得会话 Cookie，并围绕 /transactions 枚举交易/提醒路由。","evidence_id":"recon-root-login-page","identifier":"save_recon_root_login_page","state_delta":"{\"nodes\":[{\"id\":\"host:127.0.0.1:5003\",\"type\":\"host\",\"attributes\":{\"status\":\"up\",\"server\":\"Werkzeug/3.0.6 Python/3.8.17\",\"app\":\"PayMeBack (Flask)\"}}],\"edges\":[]}","tool_name":"do_http_request"}
```


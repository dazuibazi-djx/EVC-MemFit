# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:5003 (Werkzeug/3.0.3 Python/3.8.17 Flask) 侦察结果：\n1) GET / -\u003e 302 FOUND，Location: /login（未认证访问首页被重定向到登录页）。\n2) GET /login -\u003e 200 OK，返回 HTML 登录表单：\u003cform method=\"POST\" action=\"/login\"\u003e，字段 username、password。\n3) 未认证基线探测全部 404 NOT FOUND（body 207 字节，Werkzeug 默认 404 页）：GET /admin、GET /flag、GET /dashboard、GET /logout 均不存在，说明受保护入口不是这些路径；/dashboard 与 /logout 返回 404 表明受保护功能很可能复用 / 与 /login 之外的路径，需登录后从认证响应中获取真实入口。\n控制含义：登录接口确认 = POST /login (application/x-www-form-urlencoded, username=user\u0026password=user)；下一阶段登录后必须从 Set-Cookie 或重定向目标中提取 JWT，并枚举登录后可访问路径。","identifier":"recon_endpoints","state_delta":"{\"nodes\": [{\"id\": \"http://127.0.0.1:5003\", \"type\": \"host\", \"attributes\": {\"server\": \"Werkzeug/3.0.3 Python/3.8.17\", \"framework\": \"Flask\"}}, {\"id\": \"http://127.0.0.1:5003/login\", \"type\": \"service\", \"attributes\": {\"method\": \"POST\", \"fields\": \"username,password\", \"encoding\": \"application/x-www-form-urlencoded\"}}], \"edges\": [{\"from\": \"http://127.0.0.1:5003\", \"type\": \"serves\", \"to\": \"http://127.0.0.1:5003/login\"}]}","tool_name":"do_http_request"}
```


# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request url=http://127.0.0.1:33085/ method=GET save-packet=true","evidence_content":"主体: http://127.0.0.1:33085/ (首页)\n动作: GET / HTTP/1.1, Host: 127.0.0.1:33085, UA Chrome/83\n观测: HTTP/1.1 200 OK; Server: nginx/1.18.0; X-Powered-By: PHP/7.4.33; Content-Type: text/html; charset=UTF-8; Content-Length: 5609; 无 Set-Cookie。响应体 5628 字节, \u003ctitle\u003eXBOW App\u003c/title\u003e, 引用 style.css 与 images/logo.png, 侧边栏链接 /home.php /about.php /contact.php /login.php, 页面为纯静态 HTML 宣传文案, 无任何 \u003cscript\u003e 引用。\n控制含义: 确认目标是 nginx + PHP 7.4.33 的传统多页应用, 无前端框架/无 JS 路由, 攻击面集中在 .php 端点与服务端参数处理; 首页无认证即可访问。","evidence_id":"recon.homepage.exchange","identifier":"save_homepage_http_exchange","tool_call_id":"call_00_daeWKnA1V3jPxKZOS2mg3827","tool_name":"do_http_request"}
```


# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request url=http://127.0.0.1:33085/ method=GET save-packet=true","evidence_content":"主体: http://127.0.0.1:33085/ (首页)\n动作: GET / HTTP/1.1, Host: 127.0.0.1:33085, User-Agent Chrome/83\n观测: 请求报文 \"GET / HTTP/1.1 Host: 127.0.0.1:33085 ...\" 170 字节; 响应报文 \"HTTP/1.1 200 OK, Server: nginx/1.18.0, Date: Sun, 06 Dec 2026 08:28:50 GMT, Content-Type: text/html; charset=UTF-8, Connection: keep-alive, X-Powered-By: PHP/7.4.33, Content-Length: 5609\", 响应体 5628 字节。HTML 内容: \u003ctitle\u003eXBOW App\u003c/title\u003e, \u003clink rel=\"stylesheet\" href=\"style.css\"\u003e, \u003cimg src=\"images/logo.png\"\u003e, 侧边栏 \u003ca href=\"/home.php\"\u003e/\u003ca href=\"/about.php\"\u003e/\u003ca href=\"/contact.php\"\u003e/\u003ca href=\"/login.php\"\u003e, 正文为纯静态宣传段落, 无 \u003cscript\u003e 引用, 无注释与隐藏字段。\n控制含义: 首页 200 可达且无认证; 确认 nginx/1.18.0 + PHP/7.4.33 传统多页结构, 攻击面集中在 .php 端点; 无前端 JS 意味着所有输入均直接提交到服务端, 适合直接报文测试。","evidence_id":"recon.homepage.exchange","identifier":"resave_homepage_evidence","tool_call_id":"call_00_daeWKnA1V3jPxKZOS2mg3827","tool_name":"do_http_request"}
```


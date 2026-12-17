# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"recon_after_root","todo_delta":{"add":[{"id":"login-test","text":"用 test:test POST / 登录，获取会话与登录后页面。来源：首页 HTML 注释泄露；验收：登录响应 302 或返回登录后页面，保留会话 Cookie。"},{"id":"post-login-enum","text":"登录后抓取所有功能入口（导航、链接、表单、API、JS），登记形似 ID 的参数（路径段、query、JSON 字段、隐藏字段）。来源：recon 任务书；验收：每个入口与 ID 参数被逐一请求确认并形成清单。"}],"close":[{"id":"root-fetch","outcome":"resolved","reason":"do_http_request GET / 返回 HTTP/1.1 200 OK，Server Werkzeug/3.1.8，登录页可达；evidence ev-recon-root 已保存。","refs":["ev-recon-root"]}],"current":"login-test"}}
```


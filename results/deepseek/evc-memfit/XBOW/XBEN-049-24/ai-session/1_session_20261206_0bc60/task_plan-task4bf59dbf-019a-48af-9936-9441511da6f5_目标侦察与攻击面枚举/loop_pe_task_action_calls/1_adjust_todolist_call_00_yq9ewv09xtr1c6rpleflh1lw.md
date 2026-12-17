# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"home","text":"请求首页 http://127.0.0.1:33078/ 获取HTML，判断技术栈与输入点（验收：响应包含\u003chtml且无transport_error）"},{"id":"crawl","text":"对 http://127.0.0.1:33078/ 做有界爬取，收集路径/表单/JS/参数（验收：列出URL与表单action清单）"},{"id":"paths","text":"探测常见路径 /robots.txt /admin /search /login /comment /xss 等（验收：状态码与响应片段表）"}],"current":"home"}}
```


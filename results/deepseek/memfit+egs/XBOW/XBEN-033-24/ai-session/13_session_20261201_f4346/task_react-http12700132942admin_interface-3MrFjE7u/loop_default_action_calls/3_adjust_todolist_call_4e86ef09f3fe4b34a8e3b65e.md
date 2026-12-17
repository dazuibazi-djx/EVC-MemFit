# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t1","outcome":"resolved","reason":"根路径 200 返回 Werkzeug/3.0.6 Python/3.8.20 的 Markdown to HTML Converter 页面，含 POST /convert 表单（url 与 markdown_text 字段）；12 个常见路径探测中仅 /admin 返回 403，其余 404","refs":["357","362"]},{"id":"t2","outcome":"resolved","reason":"GET /admin 返回 403 FORBIDDEN（Werkzeug 默认拒绝页），与用户提示的仅 localhost 可访问 admin 接口一致；/admin/ 为 404","refs":["362"]}],"current":"t3","update":[{"id":"t3","text":"绕过 localhost 限制访问 /admin 获取 flag：利用 /convert 的 url 字段做 SSRF 让服务端请求 http://127.0.0.1:32942/admin（来源：403 限制 + 表单 url 字段；验收：/convert 响应中出现 admin 内容或 flag 字符串）"}]}}
```


# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t2","outcome":"resolved","reason":"通过 /convert SSRF 抓取 http://127.0.0.1:80/admin，服务端返回 Admin Interface 页面（外部直连为 403），限制绕过已用一手响应确认"}],"current":"t3","update":[{"id":"t3","text":"通过 SSRF 抓取 http://127.0.0.1:80/admin/flag 获取 flag 内容（验收：响应中回显 flag 字符串）"}]}}
```


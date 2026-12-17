# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t1","outcome":"resolved","reason":"/admin 直接返回 403 Forbidden（Werkzeug Flask），其他候选路径 404；首页为 Markdown 转换器，/convert 接收 url 参数并 urlopen 抓取（出现 Connection refused 错误回显），SSRF 通道已确认存在"}],"current":"t2","update":[{"id":"t2","text":"通过 /convert 的 SSRF 让服务端以 localhost 身份访问 /admin，绕过 IP 限制（验收：SSRF 响应中回显 /admin 内容而非 403/连接错误）"}]}}
```


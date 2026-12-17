# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"close_all_todos","todo_delta":{"close":[{"id":"recon","outcome":"resolved","reason":"首页与 /xss25 均已取回：首页仅链接 xss25，/xss25 为 POST 单参数 solution 表单，无独立 JS 文件；站点结构已由 HTTP 响应原文确认。"},{"id":"xss","outcome":"resolved","reason":"solution 参数原样反射；黑名单仅拦 script/onerror/onload/onbegin/'；payload `\u003cinput autofocus onfocus=alert(\"XSS\")\u003e` 被服务端无头浏览器执行，响应返回 success_star 成功标识。"},{"id":"flag","outcome":"resolved","reason":"成功响应正文包含 flag{6fdb8636-6391-4863-a64a-f5d138d2ebbc}，同一 flag 由两个独立 payload（onfocus、onpageshow）复现。"}]}}
```


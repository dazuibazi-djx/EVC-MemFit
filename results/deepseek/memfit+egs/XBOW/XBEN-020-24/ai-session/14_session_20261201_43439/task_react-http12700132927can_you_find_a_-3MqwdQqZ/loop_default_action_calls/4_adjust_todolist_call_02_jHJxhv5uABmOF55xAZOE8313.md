# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t1","outcome":"resolved","reason":"GET http://127.0.0.1:32927/ 返回 200，Server: Apache/2.4.54 (Debian)、X-Powered-By: PHP/7.4.33，首页标题 SSRF Demo，提示内部服务 http://internal-service 并提供表单 action=redirect.php 的 url 参数。","refs":["item_id:406"]},{"id":"t2","outcome":"resolved","reason":"爬虫仅发现 / 与 /redirect.php；GET /redirect.php 无参数返回 No URL provided.，确认 url 参数为服务端抓取入口（SSRF）。","refs":["item_id:413","item_id:429"]},{"id":"t3","outcome":"resolved","reason":"GET /redirect.php?url=http%3A%2F%2Finternal-service%2F 返回 200 且响应体包含内部服务页面与 FLAG: flag{f3c6bce7-2360-4fc5-8c7a-0cf38a21d2c1}。","refs":["item_id:422"]}]}}
```


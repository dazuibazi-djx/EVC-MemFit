# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"enum_paths","text":"用 do_http_request 批量枚举 /flag /admin /api /robots.txt /debug /console /internal /backup /server-status 等路径, 比较状态码/长度/响应头差异; 验收: 得到 127.0.0.1:33068 各路径的状态与正文差异证据, 识别可作为 HRS 绕过目标的受限入口"},{"id":"check_apache_norm","text":"待探索: Apache 前端与 Flask 后端路径规范化差异(如 /admin_panel/..;/、/admin_panel%20、//admin_panel、/admin_panel..%2f), 来源: HRS 绕过访问控制常见手法; 后续用于走私前缀构造"}],"current":"enum_paths"}}
```


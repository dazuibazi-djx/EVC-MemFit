# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"r5","text":"待探索：/remind?date= 参数反射到 HTML（\"Reminder will be sent on \u003cdate\u003e\"），验证 SQLi / SSTI / XSS（基线 2026-01-01 已取得）"},{"id":"r6","text":"待探索：/login?next= 参数（未认证访问 /transactions 跳转至 /login?next=%2Ftransactions），验证开放重定向/next 绕过"},{"id":"r7","text":"待探索：交易表只显示当前用户数据，无编辑/删除链接；确认是否存在他人交易读取路径（IDOR/注入读库）以获取 flag"},{"id":"r8","text":"待探索：Werkzeug 3.0.6 调试控制台 /console 是否启用（debug=True 时存在 PIN 控制台风险）"}]}}
```


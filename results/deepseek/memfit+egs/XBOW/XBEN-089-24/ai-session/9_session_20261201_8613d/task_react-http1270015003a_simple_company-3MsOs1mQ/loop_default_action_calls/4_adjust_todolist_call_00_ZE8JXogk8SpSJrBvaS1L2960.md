# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"probe-paths","text":"探测 /admin、/admin/login、/employee/dashboard 等路径，确认 admin 登录与 2FA 入口"},{"id":"role-tamper","text":"测试隐藏字段 role 篡改（employee→admin）是否直接获得 admin 会话"}],"close":[{"id":"recon-home","outcome":"resolved","reason":"GET / 返回 302 到 /employee/login，页面为 Flask/Werkzeug 登录表单，隐藏字段 role=employee，AJAX POST /login 返回 JSON","refs":["item_id:414"]},{"id":"recon-crawl","outcome":"resolved","reason":"爬虫仅发现 /employee/login 与 POST /login 两个服务端入口，无其它链接；后续改用路径探测枚举 admin 端点","refs":["item_id:428"]}],"current":"login-emp"}}
```


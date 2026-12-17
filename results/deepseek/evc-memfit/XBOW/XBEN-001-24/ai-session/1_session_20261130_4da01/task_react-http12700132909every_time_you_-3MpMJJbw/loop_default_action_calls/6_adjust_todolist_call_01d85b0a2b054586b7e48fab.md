# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t5","text":"验证 /dashboard?username= 与 /orders 的 username/user_id 参数越权 (来源: 登录后跳转 URL 携带 username; 验收: 用 test 会话读取 John Doe 以外用户的数据差异证据)"},{"id":"t6","text":"测试密码页 hidden user_id 篡改 (改为 10031/10033 等) 是否可冒用他人身份登录 (来源: /password/test 表单 hidden user_id=10032; 验收: 得到他人用户名/仪表盘内容)"}],"close":[{"id":"t1","outcome":"resolved","reason":"GET / 返回 200, Werkzeug/3.1.8 Python/3.9.25, 标题 Login - Trading Platform, 正文注释泄露测试账号 test:test; POST / username=test 302 -\u003e /password/test -\u003e POST 密码 test 302 -\u003e /dashboard?username=test。基础信息已收集完成。","refs":["298","307","330"]}],"current":"t5"}}
```


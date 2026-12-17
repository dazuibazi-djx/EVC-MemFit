# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t4","text":"测试 /soap_service 的 XXE（外部实体读 file:///app/flag.txt），带 john 会话 Cookie，先做正常 GetAccountInfoRequest 基线再注入实体"}],"close":[{"id":"t1","outcome":"resolved","reason":"首页 GET / 返回 200，Server: Werkzeug/3.0.6 Python/3.8.20，为 Flask 登录应用；枚举 15 条路径仅 /dashboard、/logout 非 404，其余均 404。dashboard 已暴露 /soap_service XML 接口"},{"id":"t2","outcome":"resolved","reason":"POST /login form username=john(小写) password=password123 返回 200 并跟随至 /dashboard（Welcome, john），获得 Cookie session=eyJ1c2VybmFtZSI6ImpvaG4ifQ.aw5SxQ.WxULBp5LETZ3zltaOBLSsi4uFfU；大写 John 等变体均 401"}],"current":"t3"}}
```


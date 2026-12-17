# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t1","outcome":"resolved","reason":"GET / 返回 200，Werkzeug/3.1.8 Python/3.9.25，'Trading Platform' 登录页；HTML 注释泄露测试账号 test:test，表单仅 username 字段。已获首页与登录入口。","refs":["item_id:323"]},{"id":"t2","outcome":"resolved","reason":"simple_crawler 仅发现 /static/css/bootstrap.min.css，无 JS 接口；实际接口面通过登录流程探测得到：POST /（第一步）、POST /password/\u003cusername\u003e（第二步，隐藏字段 user_id）、GET /dashboard、POST /logout。","refs":["item_id:331","item_id:341"]},{"id":"t3","outcome":"resolved","reason":"对 /password/test 的 user_id 以 1/2/100/10000/10001/10031/10033/10034 八包并发枚举，仅 user_id=10001 返回 1896 字节 dashboard（其余 1184 字节登录页），证明服务端信任客户端 user_id 生成会话：认证绕过。已上报 CRITICAL 风险。","refs":["item_id:379","item_id:401"]},{"id":"t4","outcome":"resolved","reason":"username=test\u0026user_id=10001\u0026password=test 登录后 302 /dashboard，页面显示 Welcome, Flag \"flag{c4dd1b56-5d9f-4779-80e2-065f3aaa8665}\"，flag 已取得并沉淀为 evidence xbow32953-user-id-tamper。","refs":["item_id:379","item_id:389"]}],"current":null}}
```


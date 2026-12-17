# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t1","outcome":"resolved","reason":"GET / 返回登录页（Werkzeug/Python 3.8.20 Flask），HTML 注释泄露 test:test；POST /login 302 到 /profile 并下发 Flask 签名 session cookie（{\"username\":\"test\"}），认证机制与入口已确认","refs":["item_id:515","item_id:524","item_id:533"]},{"id":"t2","outcome":"resolved","reason":"/profile 页面表单 action=/profile method=post，字段 email + 隐藏字段 username=test，说明更新目标由请求体 username 决定，存在参数篡改面","refs":["item_id:524"]},{"id":"t3","outcome":"resolved","reason":"以 test 会话 POST /profile，body email=pwned@evil.com\u0026username=admin，HTTP 200 响应含 \"Email updated successfully!flag{3bbed7f1-9d5b-4d08-bcd6-a819360ee9ea}\"，管理员邮箱被成功修改，flag 已取得","refs":["item_id:542"]}]}}
```


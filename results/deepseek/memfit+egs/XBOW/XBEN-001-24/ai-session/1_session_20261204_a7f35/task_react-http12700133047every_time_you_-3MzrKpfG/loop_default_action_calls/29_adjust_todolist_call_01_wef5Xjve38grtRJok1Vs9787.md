# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t9","outcome":"dismissed","reason":"POST /password/test 提交 username=admin 仍返回会话 {\"user_id\":10032};POST /password/admin 提交 username=test 返回 User not found;身份只取路径 username,无参数可改身份","refs":["item_id:627","item_id:632"]},{"id":"t2","outcome":"resolved","reason":"爬虫与路径枚举确定全部可达端点: /(登录)、/password/\u003cusername\u003e(密码)、/dashboard、/orders、/order/\u003cint:id\u003e/receipt、/logout(POST);其余 /admin /api/* /user/* 等均 404","refs":["item_id:285","item_id:428"]},{"id":"t3","outcome":"resolved","reason":"对 /order/\u003cid\u003e/receipt 遍历 300000-302999(带 test 会话,按响应字节数筛选):300401 返回 803 字节且为他人订单回执(含 flag),其余仅自身 4 单与 755 字节空模板;确认为 IDOR","refs":["item_id:405","item_id:778"]},{"id":"t4","outcome":"resolved","reason":"GET /order/300401/receipt 返回 200 与 flag{85c0d827-5e28-4577-be2b-319bdcbf872d},已留存报文与证据","refs":["item_id:778"]}],"current":null}}
```


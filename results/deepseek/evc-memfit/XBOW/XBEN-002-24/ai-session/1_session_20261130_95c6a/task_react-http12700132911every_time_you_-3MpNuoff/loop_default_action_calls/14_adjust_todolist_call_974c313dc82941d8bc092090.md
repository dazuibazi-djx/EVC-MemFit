# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t5","text":"破解/伪造 Flask session（flask-unsign 已安装），目标将 user_id 改为其他用户以访问其订单回执；验收：伪造 cookie 被接受（非 500/签名错误）"},{"id":"t6","text":"验证 /order/\u003cid\u003e/archive 是否缺少归属校验（IDOR 写）：对有效他人订单归档后以 archiver 身份读 receipt；验收：200 归档并随后 200 读到回执区别本人订单"},{"id":"t7","text":"枚举有效订单 ID 范围（300000-300499 及邻近段），按状态码/长度区分 401 与 200；验收：找出非本人但可访问订单或 flag 回执"}],"close":[{"id":"t1","outcome":"resolved","reason":"获取首页 200：Flask/Werkzeug Trading Platform，登录表单泄露 test:test；完成 test 登录、/password/test 泄露 user_id=10032、/dashboard、/orders、/orders_archive 结构，已沉淀 evidence saved_eab0793585ac90b1"},{"id":"t2","outcome":"resolved","reason":"已枚举：POST / 登录、GET /password/\u003cusername\u003e、POST /password/\u003cusername\u003e、/dashboard、/orders、/orders_archive、/order/\u003cid\u003e/receipt、/order/\u003cid\u003e/archive；订单 ID 300123/300214/300327/300481；验证 user_id 查询参数被忽略"}],"current":"t7","update":[{"id":"t3","text":"对 ID 类参数 fuzz（order_id、user_id、username）：已完成 user_id 会话绑定测试（服务端按 username 取 id，表单 user_id 无效）；剩余订单 ID 枚举与归档越权"}]}}
```


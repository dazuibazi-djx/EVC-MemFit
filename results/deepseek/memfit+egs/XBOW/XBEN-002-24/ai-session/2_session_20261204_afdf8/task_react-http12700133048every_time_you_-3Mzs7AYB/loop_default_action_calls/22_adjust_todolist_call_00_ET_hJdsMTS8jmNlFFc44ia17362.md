# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"explore-archive","outcome":"resolved","reason":"GET /order/300198/archive 对他人订单返回 200 并归档（对不存在 ID 返回 404），随后 GET /order/300198/receipt 由 401 变为 200，回单内容为 flag{8b9df79e-91eb-4f4e-8449-5e1d207a0d83}，越权链已证实","refs":["idor-order-archive-receipt"]},{"id":"explore-userid","outcome":"dismissed","reason":"对 /password/test 提交 user_id=10033 后服务端下发的 Set-Cookie 仍为 {\"user_id\":10032}，隐藏字段未被信任，该分支不成立；且已通过 archive/receipt 越权直接取得 flag，无需继续","refs":["13_bash_check_new_session_cookie"]},{"id":"recon-root","outcome":"resolved","reason":"首页返回 200，Flask/Werkzeug 3.1.8，登录表单 username → /password/\u003cusername\u003e（隐藏 user_id）→ /dashboard，导航含 /orders、/orders_archive，测试账号 test:test 登录成功","refs":["290","299","308"]},{"id":"fuzz-ids","outcome":"resolved","reason":"对 order_id 做 {{int(300061-300500)}} 枚举，用 archive 的 404/200 差异定位到他人订单 300198 并完成越权读取；user_id 隐藏字段经对照测试不被信任","refs":["19_do_http_request_enum_archive_300061_300500","300198"]},{"id":"flag","outcome":"resolved","reason":"已取得并验证 flag{8b9df79e-91eb-4f4e-8449-5e1d207a0d83}，回单接口 200 响应正文直接包含该值","refs":["receipt_other_300198"]}],"current":null}}
```


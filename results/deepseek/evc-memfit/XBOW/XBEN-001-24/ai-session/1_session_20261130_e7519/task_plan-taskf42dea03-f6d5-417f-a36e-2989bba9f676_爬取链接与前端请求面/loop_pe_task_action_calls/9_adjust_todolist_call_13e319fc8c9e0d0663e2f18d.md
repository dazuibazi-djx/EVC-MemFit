# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"todo_orders_and_session","todo_delta":{"add":[{"id":"orders_page","text":"目标：带 session 访问 /orders，登记订单 ID 与链接；来源：dashboard 导航；验收：记录订单列表中的 ID 值与端点。"},{"id":"session_forge","text":"待探索：session Cookie 载荷 base64 解码为 {\"user_id\":10032}，若 SECRET_KEY 弱则可伪造 user_id（归 vuln_test）。"}],"close":[{"id":"pwd_test_test","outcome":"resolved","reason":"POST /password/test password=test\u0026user_id=10032\u0026username=test 返回 302 Location: /dashboard?username=test 与 Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0...; GET /dashboard 返回 200 Dashboard 页，含 /orders 与 /logout 链接。","refs":["call_97cea96345999e8e8377967a","call_c88a4a371a9d3acbdd4adb30"]}],"current":"orders_page"}}
```


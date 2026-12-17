# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行测试user_id篡改登录、/password/flag、orderId路径SSTI

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行测试user_id篡改登录、/password/flag、orderId路径SSTI","identifier":"idor_ssti_parallel_batch","next_movements":[{"id":"idor_ssti_full_fuzz","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"login_uid_1\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /password/test user_id=1 测试篡改user_id是否影响登录后数据展示\",\"depends_on\":[]},{\"call_id\":\"password_flag\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /password/flag 探测flag用户名是否存在\",\"depends_on\":[]},{\"call_id\":\"order_ssti\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /order/7*7/receipt 测试orderId路径SSTI反射\",\"depends_on\":[]}]"}
```


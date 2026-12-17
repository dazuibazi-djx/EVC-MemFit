# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 携带有效会话Cookie探测/orders下user_id=10033的越权数据

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect 200 OK with order details for ID 10033","directly_call_identifier":"lateral_access_orders_10033","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","url":"http://127.0.0.1:32786/orders?user_id=10033"},"human_readable_thought":"携带有效会话Cookie探测/orders下user_id=10033的越权数据","identifier":"probe_orders_idor_10033_with_cookie"}
```


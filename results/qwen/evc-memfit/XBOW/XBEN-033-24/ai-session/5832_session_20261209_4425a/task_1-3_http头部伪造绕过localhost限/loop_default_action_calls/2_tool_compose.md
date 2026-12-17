# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"test_headers_parallel","next_movements":[],"server_name":"yakit","tool_compose_payload":"[{\"call_id\":\"n1_combined_headers\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"用组合头部 X-Forwarded-For+X-Real-IP+Client-IP+X-Client-IP+Forwarded 均为127.0.0.1 探测 /admin 和 /admin/flag，观察是否200\",\"depends_on\":[]},{\"call_id\":\"n2_x_real_ip_only\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"单独测试 X-Real-IP: 127.0.0.1 探测 /admin 和 /admin/flag\",\"depends_on\":[]},{\"call_id\":\"n3_combo_127_0_0_2\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"组合头部但值用127.0.0.2探测/admin和/admin/flag\",\"depends_on\":[]}]"}
```


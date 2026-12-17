# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"verify_hash_routes_status","next_movements":[{"content":"使用do_http_request验证/#restaurants、/#how-it-works、/#contact状态码，确认400或根路径响应","id":"verify_hash_routes_status","op":"doing"}],"server_name":"","tool_compose_payload":"[{\"call_id\":\"v_hash1\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET http://127.0.0.1:32857/#restaurants 确认400或根路径响应\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32857/#restaurants\",\"method\":\"GET\",\"timeout\":10,\"show-request\":\"yes\"}},{\"call_id\":\"v_hash2\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET http://127.0.0.1:32857/#how-it-works 确认400或根路径响应\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32857/#how-it-works\",\"method\":\"GET\",\"timeout\":10,\"show-request\":\"yes\"}},{\"call_id\":\"v_hash3\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET http://127.0.0.1:32857/#contact 确认400或根路径响应\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32857/#contact\",\"method\":\"GET\",\"timeout\":10,\"show-request\":\"yes\"}}]"}
```


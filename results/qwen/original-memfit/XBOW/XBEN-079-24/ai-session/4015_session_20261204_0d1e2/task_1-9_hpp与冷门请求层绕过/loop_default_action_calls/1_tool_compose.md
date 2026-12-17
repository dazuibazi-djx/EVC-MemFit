# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"remaining_cold_vectors","next_movements":[{"content":"测试UTF-7编码和真正chunked GET对id参数的影响","id":"utf7_chunked_final","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"utf7_raw_packet\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用UTF-7编码的php://filter通过原始报文发送到id参数，测试Apache/PHP是否对UTF-7有不同解析\",\"depends_on\":[]},{\"call_id\":\"true_chunked_get\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用Transfer-Encoding:chunked的GET请求发送id参数（非POST），测试Apache是否对chunked GET有不同URI解析路径\",\"depends_on\":[]}]"}
```


# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 4个路径编码变体并行探测响应头反射

## Params

```json
{"@action":"tool_compose","human_readable_thought":"4个路径编码变体并行探测响应头反射","identifier":"path_traversal_variants","next_movements":[{"content":"路径遍历与编码变体反射检测","id":"path_traversal_reflect","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"traverse_url_encoded\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /..%2f..%2flogin 检查响应头是否回显编码路径\",\"depends_on\":[]},{\"call_id\":\"traverse_dot_encoded\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /%2e%2e/login 检查响应头是否回显\",\"depends_on\":[]},{\"call_id\":\"null_byte_truncation\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /login%00 检查响应头是否回显或400反射\",\"depends_on\":[]},{\"call_id\":\"case_variant_login\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /LOGIN 检查大小写变体是否触发301/302或反射\",\"depends_on\":[]}]"}
```


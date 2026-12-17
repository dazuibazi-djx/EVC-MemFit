# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"fetch_root_and_page_slash","next_movements":[{"content":"获取业务端点原始HTML并定位输入点","id":"discover_input_points","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"get_root\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET / 获取主页HTML源码定位输入点\",\"depends_on\":[]},{\"call_id\":\"get_page_slash\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /page/ 获取带尾部斜杠端点HTML源码\",\"depends_on\":[]}]"}
```


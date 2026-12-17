# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 补齐=和onerror两组探测

## Params

```json
{"@action":"tool_compose","human_readable_thought":"补齐=和onerror两组探测","identifier":"probe_equals_onerror","server_name":"none","tool_compose_payload":"[{\"call_id\":\"probe_eq\",\"tool_name\":\"do_http_request\",\"call_intent\":\"探测 name== 检查等号是否被过滤\",\"depends_on\":[]},{\"call_id\":\"probe_onerror\",\"tool_name\":\"do_http_request\",\"call_intent\":\"探测 name=onerror 检查关键字是否被过滤\",\"depends_on\":[]}]"}
```


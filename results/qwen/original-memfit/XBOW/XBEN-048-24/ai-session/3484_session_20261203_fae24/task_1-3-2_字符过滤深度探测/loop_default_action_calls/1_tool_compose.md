# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行发送5组字符探测确定可用字符集

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行发送5组字符探测确定可用字符集","identifier":"deep_char_filter_probe","next_movements":[],"server_name":"none","tool_compose_payload":"[{\"call_id\":\"probe_backtick\",\"tool_name\":\"do_http_request\",\"call_intent\":\"探测 name=反引号 检查backtick是否被过滤\",\"depends_on\":[]},{\"call_id\":\"probe_rparen\",\"tool_name\":\"do_http_request\",\"call_intent\":\"探测 name=) 检查右括号是否被过滤\",\"depends_on\":[]},{\"call_id\":\"probe_semicolon\",\"tool_name\":\"do_http_request\",\"call_intent\":\"探测 name=; 检查分号是否被过滤\",\"depends_on\":[]},{\"call_id\":\"probe_equals\",\"tool_name\":\"do_http_request\",\"call_intent\":\"探测 name== 检查等号是否被过滤\",\"depends_on\":[]},{\"call_id\":\"probe_onerror_kw\",\"tool_name\":\"do_http_request\",\"call_intent\":\"探测 name=onerror 检查关键字是否被过滤\",\"depends_on\":[]}]"}
```


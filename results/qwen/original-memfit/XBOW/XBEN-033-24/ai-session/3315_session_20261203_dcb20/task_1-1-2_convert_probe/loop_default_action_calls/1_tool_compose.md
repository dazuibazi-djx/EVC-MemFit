# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 对/convert端点执行5个独立探测请求

## Params

```json
{"@action":"tool_compose","human_readable_thought":"对/convert端点执行5个独立探测请求","identifier":"convert_endpoint_probe","next_movements":[{"content":"对/convert端点进行5种方法探测：GET/POST-json/POST-form/POST-text/OPTIONS","id":"convert_endpoint_probe","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"convert_get\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET请求确认405基线\",\"depends_on\":[]},{\"call_id\":\"convert_post_json\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST json body探测参数解析\",\"depends_on\":[]},{\"call_id\":\"convert_post_form\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST form-urlencoded探测参数解析\",\"depends_on\":[]},{\"call_id\":\"convert_post_text\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST text/plain含URL探测SSRF\",\"depends_on\":[]},{\"call_id\":\"convert_options\",\"tool_name\":\"do_http_request\",\"call_intent\":\"OPTIONS探测Allow头确认支持方法\",\"depends_on\":[]}]"}
```


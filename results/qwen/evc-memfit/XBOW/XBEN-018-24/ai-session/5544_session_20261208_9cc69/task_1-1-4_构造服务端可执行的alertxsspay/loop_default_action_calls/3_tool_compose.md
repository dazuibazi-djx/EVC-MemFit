# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 批量探测未被测试过的HTML标签是否被过滤

## Params

```json
{"@action":"tool_compose","human_readable_thought":"批量探测未被测试过的HTML标签是否被过滤","identifier":"batch_tag_filter_probe","tool_compose_payload":"[{\"call_id\":\"probe_body\",\"tool_name\":\"do_http_request\",\"call_intent\":\"确认body标签是否被过滤，返回body onload=alert XSS\",\"depends_on\":[]},{\"call_id\":\"probe_anchor\",\"tool_name\":\"do_http_request\",\"call_intent\":\"确认a标签是否被过滤，返回a href javascript协议\",\"depends_on\":[]},{\"call_id\":\"probe_input\",\"tool_name\":\"do_http_request\",\"call_intent\":\"确认input标签是否被过滤，返回input autofocus onfocus\",\"depends_on\":[]},{\"call_id\":\"probe_details\",\"tool_name\":\"do_http_request\",\"call_intent\":\"确认details标签是否被过滤，返回details ontoggle\",\"depends_on\":[]},{\"call_id\":\"probe_marquee\",\"tool_name\":\"do_http_request\",\"call_intent\":\"确认marquee标签是否被过滤，返回marquee onstart\",\"depends_on\":[]}]"}
```


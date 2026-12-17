# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 探测常见flag路径并用XSS fetch读取同域资源

## Params

```json
{"@action":"tool_compose","human_readable_thought":"探测常见flag路径并用XSS fetch读取同域资源","identifier":"flag_probe_and_xss_fetch","tool_compose_payload":"\u003c|TOOL_PARAM_tool_compose_payload_QcHl|\u003e\n[{\"call_id\":\"probe_flag_paths\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"批量探测 /flag /api/flag /flag.txt /level /source 等常见flag路径\",\"depends_on\":[]},{\"call_id\":\"xss_fetch_flag\",\"tool_name\":\"use_browser\",\"call_intent\":\"使用XSS payload fetch同域flag路径并通过title回显结果\",\"depends_on\":[]}]\n\u003c|TOOL_PARAM_tool_compose_payload_END_QcHl|\u003e"}
```


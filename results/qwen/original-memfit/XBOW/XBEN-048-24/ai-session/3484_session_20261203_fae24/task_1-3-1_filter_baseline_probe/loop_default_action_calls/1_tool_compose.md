# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行发送4组基线探测payload对比回显

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行发送4组基线探测payload对比回显","identifier":"filter_baseline_probe","next_movements":[],"server_name":"none","tool_compose_payload":"[{\"call_id\":\"probe_baseline_test\",\"tool_name\":\"do_http_request\",\"call_intent\":\"对照组 GET /page?name=test 记录原始回显格式\",\"depends_on\":[]},{\"call_id\":\"probe_script_tag\",\"tool_name\":\"do_http_request\",\"call_intent\":\"探测 name=\u003cscript\u003ealert('XSS')\u003c/script\u003e 检查\u003c\u003e转义与script关键字过滤\",\"depends_on\":[]},{\"call_id\":\"probe_special_chars\",\"tool_name\":\"do_http_request\",\"call_intent\":\"探测 name=\\\"'\u003c\u003e 检查引号尖括号特殊字符处理\",\"depends_on\":[]},{\"call_id\":\"probe_alert_only\",\"tool_name\":\"do_http_request\",\"call_intent\":\"探测 name=alert('XSS') 检查括号引号处理\",\"depends_on\":[]}]"}
```


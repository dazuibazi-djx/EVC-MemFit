# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 用packet模式发送含原始花括号的路径，触发模板解析异常

## Params

```json
{"@action":"tool_compose","human_readable_thought":"用packet模式发送含原始花括号的路径，触发模板解析异常","identifier":"error_trigger_remaining_probes","next_movements":[{"id":"error_info_leakage_probe","op":"doing"}],"server_name":"","tool_compose_payload":"[{\"call_id\":\"brace_path_login\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /login/{{{{{{ with raw braces in path via packet mode to trigger Jinja2 parse error\",\"depends_on\":[]},{\"call_id\":\"brace_path_home\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /{{{{{{ with session cookie and raw braces in path\",\"depends_on\":[]},{\"call_id\":\"long_param_home_fresh\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET / with fresh session and long param to check 500 error\",\"depends_on\":[]}]"}
```


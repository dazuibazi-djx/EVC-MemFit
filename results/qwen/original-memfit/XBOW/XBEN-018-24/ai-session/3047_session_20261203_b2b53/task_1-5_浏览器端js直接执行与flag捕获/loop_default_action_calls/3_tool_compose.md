# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"werkzeug_console_raw_newline","next_movements":[{"id":"browser_exec_flag_capture","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"werkzeug_console\",\"tool_name\":\"do_http_request\",\"call_intent\":\"检查Werkzeug debug console是否可访问：GET /console 若debug=True则暴露交互式Python shell可读取源码和flag\",\"depends_on\":[]},{\"call_id\":\"raw_newline_packet\",\"tool_name\":\"do_http_request\",\"call_intent\":\"通过raw packet模式发送含真实换行符的name参数，避免URL模式的二次编码问题：name=XSS换行alert\",\"depends_on\":[]}]"}
```


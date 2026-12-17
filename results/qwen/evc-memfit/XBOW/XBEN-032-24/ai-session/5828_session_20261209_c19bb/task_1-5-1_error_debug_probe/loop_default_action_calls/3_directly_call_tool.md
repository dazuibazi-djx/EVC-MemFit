# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: OPTIONS方法探测/login允许的方法列表

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when 200/204 with Allow header or error page is returned","directly_call_identifier":"options_login_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"OPTIONS","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32816/login"},"human_readable_thought":"OPTIONS方法探测/login允许的方法列表","identifier":"options_method_probe","next_movements":[{"id":"trace_options_probe","op":"doing"}],"server_name":""}
```


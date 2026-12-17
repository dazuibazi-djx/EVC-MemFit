# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试 OPTIONS 方法及 Host: localhost:32838 绕过 /admin

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to finish if timeout","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"OPTIONS","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32838/admin"},"human_readable_thought":"测试 OPTIONS 方法及 Host: localhost:32838 绕过 /admin","identifier":"admin_options_localhost_host_bypass","next_movements":[{"id":"verb_encoding_bypass","op":"done"}]}
```


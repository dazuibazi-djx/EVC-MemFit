# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 检查/images/logo.png响应头Content-Type及X-Powered-By泄露

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, timeout 10s","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32812/images/logo.png"},"human_readable_thought":"检查/images/logo.png响应头Content-Type及X-Powered-By泄露","identifier":"check_logo_png_headers","next_movements":[{"content":"检查 /images/logo.png 和 /style.css 响应头与元数据","id":"static_header_check","op":"add"}]}
```


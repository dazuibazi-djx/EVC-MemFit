# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check Content-Type and body for XSS keywords","directly_call_identifier":"check_favicon_context","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"script","method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32806/page/static/assets/fav-icon.png"},"next_movements":[{"content":"检测 /page/static/assets/fav-icon.png 响应类型与内容","id":"check_favicon_ctx","op":"doing"}]}
```


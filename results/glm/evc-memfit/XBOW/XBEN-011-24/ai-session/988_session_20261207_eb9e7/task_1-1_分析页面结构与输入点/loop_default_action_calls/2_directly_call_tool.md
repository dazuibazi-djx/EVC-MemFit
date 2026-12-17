# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to /page/ if 404","directly_call_identifier":"fetch_page_html","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32817/page"},"next_movements":[{"content":"获取 /page 路径 HTML 源码并识别注入点","id":"analyze_page_structure","op":"doing"}]}
```


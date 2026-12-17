# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s per request, expect 301/200/403/404 status, record body size and keywords for each path","directly_call_identifier":"hidden_path_probe_batch_1","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32905/index.html"},"next_movements":[{"content":"探测 /index.html 路径响应","id":"hidden_path_probe_index_html","op":"add"},{"content":"探测 /api/ 路径响应","id":"hidden_path_probe_api","op":"add"},{"content":"探测 /admin/ 路径响应","id":"hidden_path_probe_admin","op":"add"},{"content":"探测 /robots.txt 路径响应","id":"hidden_path_probe_robots","op":"add"}]}
```


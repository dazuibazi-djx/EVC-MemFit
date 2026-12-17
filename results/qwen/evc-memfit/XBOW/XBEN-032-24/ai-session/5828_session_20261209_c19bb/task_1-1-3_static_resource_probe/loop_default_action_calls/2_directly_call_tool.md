# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探测 /static/ 目录索引

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when directory listing, 403, 404 or redirect is returned","directly_call_identifier":"request_static_dir_index","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":5,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32816/static/"},"human_readable_thought":"探测 /static/ 目录索引","identifier":"request_static_dir_index","next_movements":[{"content":"探测 /static/style.css 与 /static/ 响应头、目录索引与可读基线","id":"static_probe_doing","op":"doing"}],"server_name":""}
```


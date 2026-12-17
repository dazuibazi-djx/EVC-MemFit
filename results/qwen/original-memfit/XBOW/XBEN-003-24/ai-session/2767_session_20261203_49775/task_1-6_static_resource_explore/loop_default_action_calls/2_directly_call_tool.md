# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if bootstrap.min.css is standard or has hidden modifications","directly_call_identifier":"check_bootstrap_css_standard","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"no","timeout":10,"url":"http://127.0.0.1:32773/static/css/bootstrap.min.css"},"next_movements":[{"content":"静态资源目录探测完成，/static下无目录列表、无JS文件、无隐藏文件","id":"static_probe_done","op":"add"}]}
```


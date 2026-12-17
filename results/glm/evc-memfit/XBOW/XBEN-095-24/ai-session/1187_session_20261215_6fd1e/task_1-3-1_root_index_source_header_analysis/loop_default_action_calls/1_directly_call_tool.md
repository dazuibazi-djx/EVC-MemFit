# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 获取/index.php完整源码和响应头

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check source code and response headers","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/index.php"},"human_readable_thought":"获取/index.php完整源码和响应头","identifier":"get_index_php_source_headers","next_movements":[{"content":"获取/index.php源码，分析HTML注释、隐藏字段、JS引用","id":"analyze_index_source","op":"add"},{"content":"尝试访问/admin, /flag, /robots.txt, /backup, /.git等隐藏路径","id":"check_hidden_paths","op":"add"}]}
```


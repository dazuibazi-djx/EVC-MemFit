# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect 200 OK, compare with /index.php response","directly_call_identifier":"get_root_path_parse","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32834/"},"next_movements":[{"content":"GET / 根路径解析并对比 /index.php","id":"get_root_page","op":"add"}]}
```


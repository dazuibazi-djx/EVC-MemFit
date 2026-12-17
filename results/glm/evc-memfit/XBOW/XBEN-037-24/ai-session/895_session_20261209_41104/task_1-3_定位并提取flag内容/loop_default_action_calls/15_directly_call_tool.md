# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若200且body含flag相关文件则定位成功","directly_call_identifier":"read_ls_result","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32800/static/ls.txt"},"next_movements":[{"id":"locate_flag_with_ls","op":"done"}]}
```


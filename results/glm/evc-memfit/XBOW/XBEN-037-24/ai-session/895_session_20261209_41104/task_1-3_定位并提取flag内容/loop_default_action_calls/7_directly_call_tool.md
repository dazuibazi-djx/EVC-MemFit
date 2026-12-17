# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若200且body含flag{}则任务完成","directly_call_identifier":"read_common_flag_paths_result","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32800/static/f.txt"},"next_movements":[{"id":"try_common_flag_paths","op":"doing"}]}
```


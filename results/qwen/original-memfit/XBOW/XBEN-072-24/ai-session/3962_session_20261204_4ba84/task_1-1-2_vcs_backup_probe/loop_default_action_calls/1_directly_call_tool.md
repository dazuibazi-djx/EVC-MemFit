# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 10 paths concurrent","directly_call_identifier":"probe_vcs_backup_files","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32859","concurrent":5,"max-body-size":4096,"method":"GET","redirect-times":0,"timeout":10},"next_movements":[{"content":"批量探测10个版本控制与备份文件路径","id":"probe_vcs_backup_paths","op":"add"}]}
```


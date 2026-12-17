# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量探测Git/备份/robots路径

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 批量探测7个版本控制和备份文件路径","directly_call_identifier":"vcs_backup_file_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32830","concurrent":7,"delay-seconds":0,"https":"auto","keyword":"flag","max-body-size":4096,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"批量探测Git/备份/robots路径","next_movements":[{"id":"vcs_backup_files","op":"doing"}]}
```


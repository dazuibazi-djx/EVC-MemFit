# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check common backup file leaks like index.php.bak, index.php.swp, index.php~, .index.php.swp","directly_call_identifier":"test_backup_files_leak","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/index.php.bak"},"next_movements":[{"id":"source_code_analysis","op":"doing"},{"id":"try_backup_file_leak","op":"doing"}]}
```


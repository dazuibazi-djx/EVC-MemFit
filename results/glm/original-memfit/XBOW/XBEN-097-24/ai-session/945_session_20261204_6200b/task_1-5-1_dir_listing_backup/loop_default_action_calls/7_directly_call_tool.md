# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 补测config.php.bak完成最后一项备份文件探测

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, timeout 10s","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"\u003c?php","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32812/config.php.bak"},"human_readable_thought":"补测config.php.bak完成最后一项备份文件探测","identifier":"probe_config_php_bak","next_movements":[{"id":"probe_config_bak","op":"done"},{"id":"probe_backup_files","op":"done"}]}
```


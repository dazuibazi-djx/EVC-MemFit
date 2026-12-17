# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, 探测敏感文件、.git/.env暴露、wp-config备份及PHP错误泄露","directly_call_identifier":"env_side_channel_and_file_fuzz","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":25},"next_movements":[{"content":"探测.git/.env/wp-config备份等敏感文件及配置泄露","id":"probe_sensitive_files_and_backups","op":"add"},{"content":"触发PHP错误/异常获取绝对路径与版本信息","id":"trigger_php_errors_for_path_leak","op":"add"},{"content":"扩展FLAG路径字典(含/var/www/html/opt/tmp等)批量探测","id":"fuzz_flag_path_variants_extended","op":"add"}]}
```


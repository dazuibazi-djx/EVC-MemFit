# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200/404, record body size and keywords","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32905/wp-config.php.bak"},"identifier":"wp_config_backup_probe","next_movements":[{"content":"检查wp-config.php是否存在备份文件","id":"wp_config_backup_probe","op":"doing"},{"content":"探测是否存在phpMyAdmin、adminer等数据库管理工具","id":"wp_db_admin_tools_probe","op":"doing"},{"content":"探测/wp-sitemap.xml、/feed/等可能暴露敏感信息的路径","id":"wp_sensitive_paths_probe","op":"doing"}]}
```


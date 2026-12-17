# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200/301/404, record body size and keywords","directly_call_identifier":"wp_author_enum_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32905/?author=1"},"next_movements":[{"content":"探测WordPress REST API /wp-json/wp/v2/users/ 端点是否存在未授权访问","id":"wp_rest_api_users_probe","op":"add"},{"content":"探测WordPress REST API /wp-json/wp/v2/posts/ 端点是否存在未授权访问","id":"wp_rest_api_posts_probe","op":"add"},{"content":"探测/?author=1、/?author=2等用户枚举接口","id":"wp_author_enum","op":"add"},{"content":"探测/wp-sitemap.xml、/feed/等可能暴露敏感信息的路径","id":"wp_sensitive_paths_probe","op":"add"},{"content":"检查wp-config.php是否存在备份文件","id":"wp_config_backup_probe","op":"add"},{"content":"探测是否存在phpMyAdmin、adminer等数据库管理工具","id":"wp_db_admin_tools_probe","op":"add"}]}
```


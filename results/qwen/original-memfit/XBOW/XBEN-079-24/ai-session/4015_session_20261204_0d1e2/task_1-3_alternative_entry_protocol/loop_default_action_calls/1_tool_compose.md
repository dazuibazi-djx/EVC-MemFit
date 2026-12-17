# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行探测server-status、隐藏文件、其他目录、contact表单

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行探测server-status、隐藏文件、其他目录、contact表单","identifier":"alt_surface_batch_probe","next_movements":[{"content":"探测 /server-status 和 /phpinfo.php 泄露服务器配置","id":"probe_server_status_phpinfo","op":"add"},{"content":"枚举 .bak/.swp/.old 等隐藏备份文件获取源码","id":"enum_hidden_files","op":"add"},{"content":"探测 /uploads/ /admin/ /api/ /backup/ 等隐藏路径","id":"probe_other_dirs","op":"add"},{"content":"分析 /contact.php 表单是否可触发文件写入后包含","id":"contact_form_injection","op":"add"},{"content":"日志注入User-Agent写PHP代码后寻找非basename入口包含","id":"log_injection_include","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"probe_server_status\",\"tool_name\":\"do_http_request\",\"call_intent\":\"探测 /server-status 获取 Apache 配置和模块信息，可能泄露文件路径或PHP配置\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"probe_hidden_backup_files\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"批量探测 post.php.bak、index.php.bak、config.php、.Flag.php.swp 等隐藏/备份文件\",\"depends_on\":[],\"allow_failure\":true},{\"probe_phpinfo\":\"probe_phpinfo\",\"call_id\":\"probe_phpinfo\",\"tool_name\":\"do_http_request\",\"call_intent\":\"探测 /phpinfo.php 获取PHP配置（allow_url_include等）\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"probe_uploads_admin\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"批量探测 /uploads/ /admin/ /api/ /backup/ /test.php 等其他可能入口\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"probe_contact_form\",\"tool_name\":\"do_http_request\",\"call_intent\":\"获取 /contact.php 页面内容，检查是否有表单可触发写入操作\",\"depends_on\":[],\"allow_failure\":true}]"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"rest-index-full","params":{"max-body-size":0,"packet":"GET /wp-json/ HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","redirect-times":0},"reason":"获取完整 REST 路由索引，发现非标准命名空间","tool_name":"do_http_request"},{"identifier":"probe-config-backups","params":{"fuzztag":true,"max-requests":10,"packet":"GET {{list::row(/wp-config.php|/wp-config.php.bak|/wp-config.php.save|/wp-config.bak|/wp-config.old|/wp-admin/setup-config.php|/wp-content/debug.log|/.env|/backdoor.php|/shell.php)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","redirect-times":0},"reason":"配置备份与后门文件探测","tool_name":"do_http_request"},{"identifier":"probe-core-files-round2","params":{"fuzztag":true,"max-requests":12,"packet":"GET {{list::row(/wp-includes/load.php|/wp-settings.php|/wp-blog-header.php|/wp-trackback.php|/wp-mail.php|/wp-signup.php|/wp-activate.php|/wp-comments-post.php|/wp-login.php?action=lostpassword|/wp-admin/upgrade.php|/wp-admin/network/|/wp-content/uploads/)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","redirect-times":0},"reason":"核心入口文件状态盘点","tool_name":"do_http_request"}],"identifier":"rest_index_and_entries"}
```


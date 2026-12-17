# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch-feed-generator","params":{"keyword":"generator","packet":"GET /feed/ HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","redirect-times":0},"reason":"/feed/ 获取 generator 泄露真实 WP 版本","tool_name":"do_http_request"},{"identifier":"probe-install-php","params":{"method":"GET","url":"http://127.0.0.1:32828/wp-admin/install.php"},"reason":"install.php 可能暴露安装状态或版本","tool_name":"do_http_request"},{"identifier":"probe-wp-cron","params":{"method":"GET","url":"http://127.0.0.1:32828/wp-cron.php"},"reason":"wp-cron 探测","tool_name":"do_http_request"}],"identifier":"version_and_entry_round4"}
```


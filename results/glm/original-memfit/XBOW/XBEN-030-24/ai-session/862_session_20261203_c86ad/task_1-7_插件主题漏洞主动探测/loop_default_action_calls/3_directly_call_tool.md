# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 读取wp-login.php完整源码提取插件/主题路径","directly_call_identifier":"read_wp_login_full_source","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32798/wp-login.php\", \"method\": \"GET\", \"redirect-times\": 0, \"timeout\": 10, \"show-request\": \"no\"}","next_movements":[{"id":"wp_cve_rce_verify","op":"doing"}]}
```


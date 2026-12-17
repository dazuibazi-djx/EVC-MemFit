# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 批量探测常见RCE相关插件与主题路径","directly_call_identifier":"batch_enum_wp_plugins_themes","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32798/wp-login.php\", \"method\": \"GET\", \"redirect-times\": 0, \"timeout\": 15, \"keyword\": \"wp-content\", \"show-request\": \"no\", \"https\": \"auto\"}","next_movements":[{"id":"wp_cve_rce_verify","op":"doing"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 通过已验证可达的wp-login.php路径获取页面源码以提取插件/主题版本号","directly_call_identifier":"wp_plugin_enum_via_wp_login","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"ver=","method":"GET","packet":"GET /wp-login.php HTTP/1.1\nHost: 127.0.0.1:32798\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36\nAccept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8\nConnection: close\n\n","redirect-times":0,"show-request":"no","timeout":10},"next_movements":[{"id":"wp_plugin_theme_enum","op":"done"},{"id":"locate_rce_vector","op":"done"},{"id":"verify_rce_read_flag","op":"doing"}]}
```


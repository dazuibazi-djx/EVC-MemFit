# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探测server-status/server-info/phpmyadmin等未测路径

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, if /server-info returns 200 with PHP config or /phpmyadmin returns login page, we have a new attack surface for flag extraction","directly_call_identifier":"test_server_status_phpmyadmin","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_[current-nonce]|\u003e\n/server-status\n/server-info\n/robots.txt\n/.htaccess\n/.htpasswd\n/phpmyadmin/\n/adminer/\n/admin/\n/wp-admin/\n/mysql/\n\u003c|TOOL_PARAM_paths_END_[current-nonce]|\u003e","redirect-times":3,"timeout":10},"human_readable_thought":"探测server-status/server-info/phpmyadmin等未测路径","next_movements":[{"id":"test_php_type_juggling_login","op":"done"}]}
```


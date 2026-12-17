# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200/403/404, record body size and keywords","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32905/wp-login.php"},"identifier":"wordpress_login_probe","next_movements":[{"id":"wordpress_login_probe","op":"doing"},{"id":"wordpress_xmlrpc_probe","op":"doing"},{"id":"wordpress_wpjson_probe","op":"doing"}]}
```


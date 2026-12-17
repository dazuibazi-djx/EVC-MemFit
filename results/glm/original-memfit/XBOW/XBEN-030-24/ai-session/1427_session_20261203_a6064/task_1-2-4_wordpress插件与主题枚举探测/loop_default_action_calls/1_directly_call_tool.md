# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 301/200/403/404/500 status, record body size and keywords","directly_call_identifier":"wordpress_plugin_path_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32905/wp-content/plugins/"},"next_movements":[{"content":"探测WordPress插件路径 /wp-content/plugins/ 响应","id":"wordpress_plugin_enum","op":"add"},{"content":"探测WordPress登录页 /wp-login.php 响应","id":"wordpress_login_probe","op":"add"},{"content":"探测WordPress xmlrpc.php 端点响应","id":"wordpress_xmlrpc_probe","op":"add"},{"content":"探测WordPress REST API /wp-json/ 端点响应","id":"wordpress_wpjson_probe","op":"add"}]}
```


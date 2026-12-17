# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 验证未授权文件上传或确认需认证","directly_call_identifier":"wp_xmlrpc_upload_rce_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32798/xmlrpc.php\", \"method\": \"POST\", \"https\": \"auto\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10}","next_movements":[{"id":"wp_login_http_brute","op":"done"},{"id":"wp_xmlrpc_rce_verify","op":"done"}]}
```


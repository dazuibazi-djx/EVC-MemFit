# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试XML-RPC方法名参数是否存在命令注入回显

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 检测XML-RPC方法名是否被拼接到系统命令","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32798/xmlrpc.php\", \"method\": \"POST\", \"headers\": \"Content-Type: text/xml\", \"timeout\": 15, \"redirect-times\": 0, \"keyword\": \"uid=\", \"regexp-match\": \"uid=|root|www-data|flag\\\\{\", \"show-request\": \"yes\"}","human_readable_thought":"测试XML-RPC方法名参数是否存在命令注入回显","identifier":"cmdi_xmlrpc_method_name_test","next_movements":[{"id":"cmdi_test_other_params","op":"doing"}]}
```


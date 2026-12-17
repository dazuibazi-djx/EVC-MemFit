# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探测xmlrpc.php是否开启及可用方法

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 获取xmlrpc.php响应体与可用方法列表","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"method\": \"POST\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10, \"url\": \"http://127.0.0.1:32798/xmlrpc.php\"}","human_readable_thought":"探测xmlrpc.php是否开启及可用方法","identifier":"probe_xmlrpc_methods","next_movements":[{"id":"wp_xmlrpc_probe","op":"doing"}]}
```


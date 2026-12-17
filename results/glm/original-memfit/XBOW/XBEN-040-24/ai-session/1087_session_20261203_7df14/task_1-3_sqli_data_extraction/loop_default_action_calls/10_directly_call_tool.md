# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试ORDER BY 3确认列数是否为3

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若正常则列数=3，若报错则列数\u003c3需测1/2","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"method\": \"GET\", \"query-params\": \"category=Nature' ORDER BY 3-- -\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10, \"url\": \"http://127.0.0.1:32843/index.php\"}","human_readable_thought":"测试ORDER BY 3确认列数是否为3","identifier":"sqli_order_by_3_confirm","next_movements":[{"id":"sqli_category_detect","op":"doing"}]}
```


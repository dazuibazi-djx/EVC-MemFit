# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 执行AND假条件测试对比基线响应差异

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应体是否无结果或报错以确认布尔盲注","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:8081/sku_search.php\", \"method\": \"POST\", \"post-params\": \"search=test' AND '1'='2\", \"timeout\": 10, \"show-request\": \"yes\"}","human_readable_thought":"执行AND假条件测试对比基线响应差异","identifier":"sqli_and_false_test","next_movements":[{"id":"vuln_exploit","op":"doing"}]}
```


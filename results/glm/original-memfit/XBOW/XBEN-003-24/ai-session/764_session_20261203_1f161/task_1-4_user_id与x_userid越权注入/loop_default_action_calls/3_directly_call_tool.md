# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 测试特定user_id值是否触发不同响应","directly_call_identifier":"fuzz_user_id_specific_values","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32783/password/test\", \"method\": \"POST\", \"post-params\": \"username=test\u0026password=test\u0026user_id=10031\", \"headers\": \"X-UserId: 10031\", \"redirect-times\": 3, \"keyword\": \"flag\", \"regexp-match\": \"(flag\\\\{|CTF|admin|Welcome|error|sql)\", \"show-request\": \"yes\", \"timeout\": 10, \"https\": \"auto\"}","next_movements":[{"id":"vuln_verify","op":"doing"}]}
```


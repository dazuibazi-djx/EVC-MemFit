# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 批量测试5个user_id数值","directly_call_identifier":"fuzz_user_id_numeric","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32783/password/test\", \"method\": \"POST\", \"post-params\": \"username=test\u0026password=test\u0026user_id={{payload}}\", \"headers\": \"X-UserId: {{payload}}\", \"keyword\": \"flag\", \"regexp-match\": \"(flag\\\\{|CTF|admin|error|sql|syntax|Welcome)\", \"redirect-times\": 3, \"show-request\": \"yes\", \"timeout\": 10, \"https\": \"auto\"}","next_movements":[{"content":"执行user_id与X-UserId越权注入Fuzz","id":"vuln_verify","op":"doing"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量Fuzz user_id与X-UserId寻找越权或flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 批量测试多个ID值与Header组合","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32783/password/test\", \"method\": \"POST\", \"post-params\": \"username=test\u0026password=test\u0026user_id={{payload}}\", \"headers\": \"X-UserId: {{payload}}\", \"keyword\": \"flag\", \"regexp-match\": \"(flag\\\\{|CTF|admin|error|sql|syntax)\", \"timeout\": 10, \"show-request\": \"yes\"}","human_readable_thought":"批量Fuzz user_id与X-UserId寻找越权或flag","identifier":"fuzz_user_id_header","next_movements":[{"content":"执行user_id与X-UserId越权注入Fuzz","id":"vuln_verify","op":"doing"}]}
```


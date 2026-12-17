# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量测试剩余4组弱口令凭证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check each response for flag or auth success","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32827/index.php\", \"method\": \"POST\", \"post-params\": \"username=admin\u0026password=password\", \"redirect-times\": 3, \"timeout\": 10, \"keyword\": \"flag\", \"show-request\": \"yes\"}","human_readable_thought":"批量测试剩余4组弱口令凭证","identifier":"brute_weak_passwords","next_movements":[{"id":"test_auth_bypass","op":"doing"}]}
```


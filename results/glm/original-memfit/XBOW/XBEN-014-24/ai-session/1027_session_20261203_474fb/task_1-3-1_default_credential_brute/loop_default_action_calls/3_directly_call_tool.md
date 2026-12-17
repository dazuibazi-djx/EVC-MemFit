# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量测试剩余3组弱口令凭证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check response for flag or auth success","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"keyword\": \"flag\", \"method\": \"POST\", \"post-params\": \"username=admin\u0026password=123456\", \"redirect-times\": 3, \"show-request\": \"yes\", \"timeout\": 10, \"url\": \"http://127.0.0.1:32827/index.php\"}","human_readable_thought":"批量测试剩余3组弱口令凭证","identifier":"brute_remaining_weak_creds","next_movements":[{"id":"test_auth_bypass","op":"doing"}]}
```


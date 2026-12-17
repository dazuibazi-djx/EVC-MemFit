# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量测试弱口令与SQL注入变体完成认证绕过验证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 覆盖弱口令+注入payload观察响应差异","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32843/admin.php\", \"method\": \"POST\", \"post-params\": \"username=admin\u0026password=admin\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10}","human_readable_thought":"批量测试弱口令与SQL注入变体完成认证绕过验证","identifier":"batch_auth_test","next_movements":[{"id":"auth_weak_creds","op":"doing"},{"id":"auth_enum_check","op":"doing"}]}
```


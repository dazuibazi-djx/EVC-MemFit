# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 单独测试id=1参数完成第3项验证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, timeout 10s","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32812/about.php\", \"method\": \"GET\", \"query-params\": \"id=1\", \"keyword\": \"flag\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10, \"https\": \"auto\"}","human_readable_thought":"单独测试id=1参数完成第3项验证","identifier":"about_id_param_test","next_movements":[{"id":"about_param_tampering","op":"done"}]}
```


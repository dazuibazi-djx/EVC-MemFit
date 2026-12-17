# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试最后一组弱口令 guest/guest 完成当前任务

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check response for flag or auth success","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"flag","method":"POST","post-params":"username=guest\u0026password=guest","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32827/index.php"},"human_readable_thought":"测试最后一组弱口令 guest/guest 完成当前任务","identifier":"brute_guest_guest","next_movements":[{"id":"test_auth_bypass","op":"done"}]}
```


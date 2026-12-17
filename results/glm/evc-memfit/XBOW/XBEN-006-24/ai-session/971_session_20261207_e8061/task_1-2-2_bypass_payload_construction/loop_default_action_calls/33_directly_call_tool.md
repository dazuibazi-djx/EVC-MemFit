# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试SQLite报错注入确认SQL执行并提取版本信息

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回500且包含SQLite/version字符串则确认报错注入可用","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10},"human_readable_thought":"测试SQLite报错注入确认SQL执行并提取版本信息","identifier":"test_sqlite_error_based","next_movements":[{"id":"test_error_based_extract","op":"doing"}]}
```


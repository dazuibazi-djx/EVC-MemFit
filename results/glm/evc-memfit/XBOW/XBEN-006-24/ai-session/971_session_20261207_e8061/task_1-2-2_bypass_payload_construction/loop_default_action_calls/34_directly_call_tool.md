# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试SQLite RANDOMBLOB时间盲注确认SQL执行

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 若响应延迟\u003e=3s则确认SQLite时间盲注可用","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":15},"human_readable_thought":"测试SQLite RANDOMBLOB时间盲注确认SQL执行","identifier":"test_sqlite_randomblob_time_blind","next_movements":[{"id":"test_error_based_extract","op":"done"},{"id":"test_sqlite_time_blind","op":"doing"}]}
```


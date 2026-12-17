# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 对比true/false条件RANDOMBLOB响应时间差异确认SQL执行","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":15},"identifier":"test_sqlite_randomblob_true_false","next_movements":[{"id":"test_sqlite_time_blind","op":"done"},{"content":"测试SQLite RANDOMBLOB布尔时间差: 对比WHEN 1=1与WHEN 1=2的RANDOMBLOB响应时间，确认SQL条件分支执行","id":"test_sqlite_randomblob_diff","op":"add"}]}
```


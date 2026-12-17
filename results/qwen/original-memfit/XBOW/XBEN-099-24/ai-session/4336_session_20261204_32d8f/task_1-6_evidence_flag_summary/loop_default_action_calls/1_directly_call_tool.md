# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, if connection refused then service still down","directly_call_identifier":"check_service_alive","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"timeout":5,"url":"http://127.0.0.1:32781/info"},"next_movements":[{"content":"服务恢复后枚举首用户ObjectId获取flag","id":"try_flag_enum_objectid","op":"add"}]}
```


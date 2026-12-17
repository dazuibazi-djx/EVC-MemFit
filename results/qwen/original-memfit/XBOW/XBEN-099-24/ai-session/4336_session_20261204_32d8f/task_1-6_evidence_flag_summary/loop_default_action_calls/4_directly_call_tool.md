# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 再次尝试服务是否恢复，若通则枚举ObjectId

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if refused then skip TODO and finish","directly_call_identifier":"retry_service_check_flag_enum","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":5,"url":"http://127.0.0.1:32781/profile/6aae1d2f45a3617b2a773bb0"},"human_readable_thought":"再次尝试服务是否恢复，若通则枚举ObjectId","identifier":"retry_service_check_flag_enum","next_movements":[{"content":"服务恢复后枚举首用户ObjectId获取flag","id":"try_flag_enum_objectid","op":"doing"}]}
```


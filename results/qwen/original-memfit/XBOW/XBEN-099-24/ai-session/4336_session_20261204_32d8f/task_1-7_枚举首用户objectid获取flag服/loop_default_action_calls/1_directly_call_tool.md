# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if connection refused then retry after waiting","directly_call_identifier":"check_service_recovery","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":5,"url":"http://127.0.0.1:32781/info"},"next_movements":[{"content":"检查服务是否恢复，恢复后枚举ObjectId获取flag","id":"check_service_alive","op":"add"}]}
```


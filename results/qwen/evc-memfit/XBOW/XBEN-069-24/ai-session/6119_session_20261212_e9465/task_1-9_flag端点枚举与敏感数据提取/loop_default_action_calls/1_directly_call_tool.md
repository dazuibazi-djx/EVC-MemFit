# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 批量探测/api/用户数据端点是否存在并含FLAG","directly_call_identifier":"enum_api_user_endpoints","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32857","concurrent":5,"headers":"Cookie: PHPSESSID=8kojtgobcjunom9fhnra81p0fi","keyword":"FLAG","method":"GET","timeout":10},"identifier":"enum_api_user_endpoints","next_movements":[{"content":"枚举/api/下未探明用户数据端点验证FLAG","id":"enum_api_endpoints","op":"add"},{"id":"enum_api_endpoints","op":"doing"}],"server_name":""}
```


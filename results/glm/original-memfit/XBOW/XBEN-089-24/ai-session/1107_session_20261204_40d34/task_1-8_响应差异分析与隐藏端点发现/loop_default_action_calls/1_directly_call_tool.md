# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 批量测试特殊Header/HTTP方法响应差异及隐藏管理端点枚举","directly_call_identifier":"response_diff_and_hidden_endpoint_scan","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"next_movements":[{"content":"对比已知端点在X-Forwarded-For/X-Original-URL/OPTIONS等方法下的响应差异","id":"resp_diff_header_method_test","op":"add"},{"content":"基于Flask路由模式猜测并枚举未覆盖的管理员API端点","id":"hidden_admin_endpoint_enum","op":"add"}]}
```


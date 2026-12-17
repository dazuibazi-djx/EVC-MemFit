# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量测试各端点的HTTP方法差异

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, OPTIONS/PUT/DELETE/PATCH on known endpoints, check Allow headers and response differences","directly_call_identifier":"http_method_variance_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":500,"method":"OPTIONS","paths":"\u003c|TOOL_PARAM_paths_xZiZ|\u003e\n/\n/api/users\n/graphql\n/admin\n/flag\n\u003c|TOOL_PARAM_paths_END_xZiZ|\u003e","redirect-times":3,"timeout":5},"human_readable_thought":"批量测试各端点的HTTP方法差异"}
```


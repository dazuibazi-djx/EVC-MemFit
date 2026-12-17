# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, force stop if \u003e15s","directly_call_identifier":"probe_common_json_endpoints_v2","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32788","concurrent":10,"max-body-size":4096,"method":"GET","timeout":10},"identifier":"probe_common_json_endpoints_v2","next_movements":[{"content":"使用已认证Cookie及Accept:application/json头部批量探测常见API端点，获取200状态码并提取响应中的业务ID。","id":"probe_json_api_paths_v2","op":"add"}]}
```


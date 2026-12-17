# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证无害占位符请求不触发XSS标签反射","directly_call_identifier":"negative_baseline_request","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"onload","method":"GET","query-params":"name=SAFE_PLACEHOLDER_12345","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32809/page"},"next_movements":[{"id":"negative_baseline_request","op":"doing"}]}
```


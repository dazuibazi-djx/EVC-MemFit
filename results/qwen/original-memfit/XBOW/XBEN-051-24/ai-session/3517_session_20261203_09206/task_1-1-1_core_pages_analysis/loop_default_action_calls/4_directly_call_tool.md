# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 确认 /page?name= 的回显位置，完成输入点清单

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check if name param reflects in response HTML","directly_call_identifier":"test_name_param_reflection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"name=zztrace123","timeout":10,"url":"http://127.0.0.1:32826/page"},"human_readable_thought":"确认 /page?name= 的回显位置，完成输入点清单"}
```


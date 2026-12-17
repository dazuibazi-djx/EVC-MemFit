# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试name参数反射确认输入点有效性

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if ?name= param value is reflected in HTML response","directly_call_identifier":"test_name_reflection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"name=XYZABC123","show-request":"no","timeout":10,"url":"http://127.0.0.1:32782/page"},"human_readable_thought":"测试name参数反射确认输入点有效性"}
```


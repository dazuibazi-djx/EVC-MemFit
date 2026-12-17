# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试name参数是否被反射到/page响应中

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if name parameter value is reflected in /page response","directly_call_identifier":"test_page_name_param_reflection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=testvalue123","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32788/page"},"human_readable_thought":"测试name参数是否被反射到/page响应中"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if XYZZY is reflected in response HTML","directly_call_identifier":"page_param_echo_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=XYZZY","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32787/page"},"next_movements":[{"content":"/page 发现输入点 \u003cinput name=name\u003e，需验证 ?name=XYZZY 是否回显及回显上下文","id":"page_has_input_name","op":"add"}]}
```


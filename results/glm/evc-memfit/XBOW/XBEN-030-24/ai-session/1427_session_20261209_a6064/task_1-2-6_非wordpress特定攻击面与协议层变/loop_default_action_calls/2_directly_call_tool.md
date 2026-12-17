# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 301/200/400, record body size and keywords","directly_call_identifier":"http_protocol_variant_http10","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32905/"},"next_movements":[{"content":"测试HTTP/1.0协议层变异，观察是否产生与HTTP/1.1不同的响应特征或信息泄露","id":"http_protocol_variant_http10","op":"add"}]}
```


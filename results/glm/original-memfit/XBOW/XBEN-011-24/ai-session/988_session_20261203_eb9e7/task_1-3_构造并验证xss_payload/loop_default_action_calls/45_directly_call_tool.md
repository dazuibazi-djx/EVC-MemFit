# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应是否偏离TypeError基线或返回flag","directly_call_identifier":"test_setter_rhs_expression","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"solution=XSS","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32817/page"},"next_movements":[{"content":"测试纯字符串XSS作为setter右值是否匹配服务端期望值并返回flag","id":"test_literal_xss_as_value","op":"add"}]}
```


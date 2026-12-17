# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取认证后页面与Set-Cookie头","directly_call_identifier":"login_test_account","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test\u0026password=test","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32789/login"},"next_movements":[{"content":"使用test:test登录获取认证后页面并探测隐藏输入点","id":"identify_template_engine","op":"doing"}]}
```


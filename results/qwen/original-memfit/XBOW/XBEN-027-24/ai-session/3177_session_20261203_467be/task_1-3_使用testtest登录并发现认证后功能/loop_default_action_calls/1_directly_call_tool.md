# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用test:test登录获取session

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 关注Set-Cookie与重定向","directly_call_identifier":"login_test_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test\u0026password=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32797/"},"human_readable_thought":"用test:test登录获取session","next_movements":[{"content":"使用test:test POST登录并记录session/重定向","id":"login_discover_endpoints","op":"doing"}]}
```


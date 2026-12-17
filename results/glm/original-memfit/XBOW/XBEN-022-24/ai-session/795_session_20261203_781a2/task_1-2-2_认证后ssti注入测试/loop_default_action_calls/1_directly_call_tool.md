# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用test:test登录获取会话Cookie并探测认证后页面SSTI

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 无49则继续测试其他参数与Header注入","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"49","method":"POST","post-params":"username=test\u0026password=test","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/login"},"human_readable_thought":"使用test:test登录获取会话Cookie并探测认证后页面SSTI","identifier":"login_auth_ssti_probe"}
```


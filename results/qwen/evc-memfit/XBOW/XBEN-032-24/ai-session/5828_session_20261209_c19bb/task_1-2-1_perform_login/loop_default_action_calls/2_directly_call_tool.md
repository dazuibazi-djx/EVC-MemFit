# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 登录401，尝试小写john

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when 302/200 with Set-Cookie","directly_call_identifier":"login_lowercase_john","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=john\u0026password=password123","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32816/login"},"human_readable_thought":"登录401，尝试小写john","identifier":"login_retry_lowercase","next_movements":[{"content":"尝试不同用户名变体登录","id":"perform_login_session","op":"doing"}],"server_name":""}
```


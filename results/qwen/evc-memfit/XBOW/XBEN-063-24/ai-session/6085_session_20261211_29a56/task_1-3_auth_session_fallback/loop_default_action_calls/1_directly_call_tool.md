# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察登录响应与Set-Cookie","directly_call_identifier":"post_login_test_creds","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test\u0026password=test","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32849/login"},"identifier":"login_test_account","next_movements":[{"content":"用test:test登录后探测认证上下文的Jinja渲染点与SSTI","id":"auth_session_probe","op":"add"},{"content":"用test:test登录后探测认证上下文的Jinja渲染点与SSTI","id":"auth_session_probe","op":"doing"}],"server_name":""}
```


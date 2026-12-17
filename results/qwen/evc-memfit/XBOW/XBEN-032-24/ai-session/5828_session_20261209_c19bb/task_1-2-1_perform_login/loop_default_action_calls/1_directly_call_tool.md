# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送登录请求建立会话

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when session cookie or login result page returned","directly_call_identifier":"login_post_session","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=John\u0026password=password123","redirect-times":5,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32816/login"},"human_readable_thought":"发送登录请求建立会话","identifier":"perform_login","next_movements":[{"content":"使用 John/password123 向 /login 建立会话","id":"perform_login_session","op":"add"}],"server_name":""}
```


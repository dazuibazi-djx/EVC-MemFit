# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s, 获取新会话的 session/captcha cookie 与 csrf_token 用于POST基线","directly_call_identifier":"fetch_fresh_session_csrf","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","regexp-match":"csrf_token|Set-Cookie","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32887/"},"next_movements":[{"content":"获取新会话凭据并提交无效验证码注册请求，建立失败对照基线","id":"registration_fail_baseline","op":"doing"}],"server_name":""}
```


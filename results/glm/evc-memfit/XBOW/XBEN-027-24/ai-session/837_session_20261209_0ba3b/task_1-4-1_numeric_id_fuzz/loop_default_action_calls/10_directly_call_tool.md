# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 登录并跟随重定向以获取会话Cookie用于后续Fuzz

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to packet mode if cookie still missing","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test\u0026password=test","redirect-times":5,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32793/"},"human_readable_thought":"登录并跟随重定向以获取会话Cookie用于后续Fuzz","identifier":"login_follow_redirect_get_cookies","next_movements":[{"id":"fuzz_with_session_cookie","op":"doing"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试小写用户名john登录

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302 or Set-Cookie on success","directly_call_identifier":"login_lowercase_john","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=john\u0026password=password123","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32837/login"},"human_readable_thought":"尝试小写用户名john登录","next_movements":[{"id":"inspect_login_form","op":"done"},{"id":"auth_john","op":"doing"}]}
```


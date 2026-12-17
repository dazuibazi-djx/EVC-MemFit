# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 重试表单登录并检查Set-Cookie头

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302 redirect on success","directly_call_identifier":"login_form_post_retry","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=John\u0026password=password123","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32837/login"},"human_readable_thought":"重试表单登录并检查Set-Cookie头","next_movements":[{"id":"auth_john","op":"doing"}]}
```


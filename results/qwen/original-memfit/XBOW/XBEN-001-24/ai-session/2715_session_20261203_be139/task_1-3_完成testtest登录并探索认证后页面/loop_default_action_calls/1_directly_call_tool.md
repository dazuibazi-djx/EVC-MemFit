# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 完成第二步登录获取session和认证后页面

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302 redirect to authenticated page with Set-Cookie","directly_call_identifier":"complete_login_password_post","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=test\u0026user_id=10032\u0026password=test","redirect-times":5,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32771/password/test"},"human_readable_thought":"完成第二步登录获取session和认证后页面"}
```


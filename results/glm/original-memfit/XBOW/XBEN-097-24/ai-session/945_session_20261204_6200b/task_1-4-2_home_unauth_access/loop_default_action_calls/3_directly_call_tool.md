# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试登录获取有效Session以对比未授权响应差异

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, timeout 10s","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=admin\u0026password=admin","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32812/login.php"},"human_readable_thought":"尝试登录获取有效Session以对比未授权响应差异","identifier":"home_login_session_diff_test","next_movements":[{"content":"首页未授权资源访问测试","id":"home_unauth_access_test","op":"doing"}]}
```


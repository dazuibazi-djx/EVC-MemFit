# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 改用已知admin密码直接登录，绕过session伪造格式问题

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302 redirect to /profile confirming admin login success","directly_call_identifier":"login_admin_direct_credentials","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Content-Type: application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"username=admin\u0026password=adminpass","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32807/login"},"human_readable_thought":"改用已知admin密码直接登录，绕过session伪造格式问题","next_movements":[{"content":"SECRET_KEY已知但手动HMAC签名与Werkzeug不匹配，改用admin/adminpass直接登录验证提权闭环","id":"fix_session_forgery","op":"doing"}]}
```


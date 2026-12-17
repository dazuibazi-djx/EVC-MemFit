# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"form_admin_correct_pw","params":{"form":{"password":"test","user_id":"10032","username":"admin"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32936/password/test"},"reason":"表单 username=admin + 正确密码，观察签发的 JWT 身份","tool_name":"do_http_request"},{"identifier":"form_admin_wrong_pw","params":{"form":{"password":"wrong","user_id":"10032","username":"admin"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32936/password/test"},"reason":"表单 username=admin + 错误密码对照，判定是否按表单用户名查库","tool_name":"do_http_request"}],"identifier":"test_form_username_controls_jwt"}
```


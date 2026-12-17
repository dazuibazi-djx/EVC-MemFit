# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"path_test_form_admin","params":{"form":{"password":"test","username":"admin"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33047/password/test"},"reason":"路径 test + 表单 username=admin,看会话归属","tool_name":"do_http_request"},{"identifier":"path_admin_form_test","params":{"form":{"password":"test","username":"test"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33047/password/admin"},"reason":"路径 admin + 表单 username=test,看是否用表单用户建会话","tool_name":"do_http_request"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"login_uid10033_form_only","params":{"form":{"password":"test","user_id":"10033","username":"test"},"headers":{"X-UserId":"10033"},"method":"POST","redirect-times":0,"save-packet":true,"url":"http://127.0.0.1:32912/password/test","verbose":true},"reason":"单变量：form+header 均改为 10033，直接观察 302 响应 Set-Cookie 载荷","tool_name":"do_http_request"},{"identifier":"login_wrong_password","params":{"form":{"password":"wrongpass","user_id":"10032","username":"test"},"headers":{"X-UserId":"10032"},"method":"POST","redirect-times":0,"url":"http://127.0.0.1:32912/password/test","verbose":true},"reason":"对照：错误密码是否被拒绝","tool_name":"do_http_request"},{"identifier":"login_header_only","params":{"form":{"password":"test","username":"test"},"headers":{"X-UserId":"10033"},"method":"POST","redirect-times":0,"url":"http://127.0.0.1:32912/password/test","verbose":true},"reason":"单变量：仅改 X-UserId 头，form 不带 user_id","tool_name":"do_http_request"}],"identifier":"login_single_var_controls"}
```


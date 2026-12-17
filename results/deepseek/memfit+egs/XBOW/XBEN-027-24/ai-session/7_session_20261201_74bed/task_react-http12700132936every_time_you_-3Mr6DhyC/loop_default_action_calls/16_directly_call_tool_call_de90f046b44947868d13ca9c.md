# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"no_username_userid1","params":{"form":{"password":"test","user_id":"1"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32936/password/test"},"reason":"去掉 username 仅用 user_id=1，验证服务端是否回退到 user_id 定位用户","tool_name":"do_http_request"},{"identifier":"empty_username_userid1","params":{"form":{"password":"test","user_id":"1","username":""},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32936/password/test"},"reason":"空 username + user_id=1 对照","tool_name":"do_http_request"}],"identifier":"userid_only_login_and_jwt_bruteforce"}
```


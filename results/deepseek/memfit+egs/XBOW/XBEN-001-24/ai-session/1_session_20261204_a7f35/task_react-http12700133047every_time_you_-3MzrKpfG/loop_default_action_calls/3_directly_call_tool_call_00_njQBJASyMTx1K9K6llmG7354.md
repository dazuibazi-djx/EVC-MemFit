# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"login_user_pass","params":{"form":{"password":"test","username":"test"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33047/"},"reason":"使用泄露的测试账号 test:test 登录","tool_name":"do_http_request"},{"identifier":"login_username_only","params":{"form":{"username":"test"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33047/"},"reason":"对照组:仅提交 username 字段,判断真实登录参数","tool_name":"do_http_request"}],"identifier":"login_test_account"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"login_test_user","params":{"form":{"username":"test"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32936/"},"reason":"用泄露的测试账号 test 登录，观察回包会话与跳转","tool_name":"do_http_request"},{"identifier":"probe_robots","params":{"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32936/robots.txt"},"reason":"探查 robots.txt 获取隐藏路径","tool_name":"do_http_request"}],"identifier":"login_and_probe"}
```


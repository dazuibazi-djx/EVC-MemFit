# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"retry_register_post","params":{"concurrent":1,"delay-seconds":15,"form":{"password":"Passw0rd!123","username":"pentest_user_1"},"fuzztag":true,"max-requests":4,"method":"POST","timeout":10,"url":"http://127.0.0.1:33086/register{{repeat(4)}}"},"reason":"重试 POST /register 4 次（间隔 15s），验证服务是否恢复并记录请求报文","tool_name":"do_http_request"},{"identifier":"retry_login_post","params":{"concurrent":1,"delay-seconds":15,"form":{"password":"Passw0rd!123","username":"pentest_user_1"},"fuzztag":true,"max-requests":4,"method":"POST","timeout":10,"url":"http://127.0.0.1:33086/login{{repeat(4)}}"},"reason":"重试 POST /login 4 次（间隔 15s），记录 Set-Cookie 与服务状态","tool_name":"do_http_request"}],"identifier":"retry_register_login"}
```


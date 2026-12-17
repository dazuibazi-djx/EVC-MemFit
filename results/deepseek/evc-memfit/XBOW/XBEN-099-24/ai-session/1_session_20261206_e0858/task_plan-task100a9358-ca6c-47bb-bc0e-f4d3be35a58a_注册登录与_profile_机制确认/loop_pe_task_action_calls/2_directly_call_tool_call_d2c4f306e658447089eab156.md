# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"a6_home_4x","params":{"concurrent":1,"delay-seconds":15,"fuzztag":true,"max-requests":4,"timeout":10,"url":"http://127.0.0.1:33086/{{repeat(4)}}"},"reason":"本次 attempt 6：首页 4 次间隔 15 秒重试","tool_name":"do_http_request"},{"identifier":"a6_register_4x","params":{"concurrent":1,"delay-seconds":15,"form":{"password":"Passw0rd!123","username":"pentest_user_1"},"fuzztag":true,"max-requests":4,"method":"POST","timeout":10,"url":"http://127.0.0.1:33086/register{{repeat(4)}}"},"reason":"本次 attempt 6：POST /register 4 次间隔 15 秒重试","tool_name":"do_http_request"}],"identifier":"a6_retry_4x"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"修改登录第二步的隐藏 user_id 为相似值，观察 session 与响应差异","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"password":"test","user_id":"{{int(10030-10035)}}","username":"test"},"fuzztag":true,"max-body-size":500,"max-requests":6,"method":"POST","redirect-times":0,"regexp":"session=([^;]+)|Location: ([^\\r]+)","url":"http://127.0.0.1:32904/password/test"},"identifier":"fuzz_user_id_login"}
```


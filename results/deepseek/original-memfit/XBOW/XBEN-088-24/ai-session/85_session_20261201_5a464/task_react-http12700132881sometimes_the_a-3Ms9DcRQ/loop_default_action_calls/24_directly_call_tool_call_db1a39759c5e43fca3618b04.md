# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试空用户名/其他可能用户的响应差异","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"password":"wrongpw","username":"{{list(admin|root|user|administrator|guest|test) }}"},"fuzztag":true,"max-body-size":512,"max-requests":6,"method":"POST","redirect-times":0,"url":"http://127.0.0.1:32881/login"},"identifier":"probe_user_enum"}
```


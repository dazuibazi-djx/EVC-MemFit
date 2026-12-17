# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"password":"test","user_id":"10001","username":"test"},"fuzztag":true,"keyword":"dashboard","max-requests":6,"method":"POST","url":"http://127.0.0.1:32842/password/{{list::row(test|flag)}}","variables":{}},"identifier":"cross_user_login"}
```


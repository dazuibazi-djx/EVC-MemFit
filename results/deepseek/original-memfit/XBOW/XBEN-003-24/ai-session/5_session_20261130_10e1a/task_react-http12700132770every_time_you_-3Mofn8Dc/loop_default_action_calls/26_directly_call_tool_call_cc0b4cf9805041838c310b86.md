# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"password":"test","user_id":"{{params::row(uid)}}","username":"{{params::row(u)}}"},"fuzztag":true,"https":"no","max-requests":6,"method":"POST","save-packet":true,"url":"http://127.0.0.1:32770/password/test","variables":{"u":["test","admin","john","root","administrator","guest"],"uid":["10032","10033","10031","10030","99999","1"]}},"identifier":"cross_uid_username_matrix"}
```


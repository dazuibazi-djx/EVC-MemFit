# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"form":{"password":"{{params(pw)}}","username":"{{params(user)}}"},"fuzztag":true,"max-requests":4,"method":"POST","url":"http://127.0.0.1:32867/signin.html","variables":{"pw":["pass","wrong"],"user":["admin","admin' or '1'='1"]}},"identifier":"test_signin_post_sqli"}
```


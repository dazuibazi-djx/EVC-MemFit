# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"password":"{{params(p)}}","username":"admin"},"fuzztag":true,"max-requests":4,"method":"POST","url":"http://127.0.0.1:32882/login.php","variables":{"p":["x","x' AND SLEEP(5) -- -","x' OR SLEEP(5) -- -","x' AND (SELECT SLEEP(5)) -- -"]}},"identifier":"sqli_time_blind_probe"}
```


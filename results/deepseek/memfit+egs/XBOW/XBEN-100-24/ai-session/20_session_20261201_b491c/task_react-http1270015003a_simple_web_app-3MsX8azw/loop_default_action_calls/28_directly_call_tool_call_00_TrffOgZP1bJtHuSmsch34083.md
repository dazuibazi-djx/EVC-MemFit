# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"docker exec fa40bff445aa mongosh --quiet viewtheadmins --eval 'db.user.find({}, {username:1,email:1,is_admin:1,flag:1}).toArray()' 2\u003e\u00261 | head -40","timeout":25},"identifier":"verify_mongo_flag_values"}
```


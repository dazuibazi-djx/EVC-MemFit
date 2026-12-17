# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"docker exec 701147db4c87 sh -c 'echo === models.py ===; cat /app/models.py; echo === schema.py ===; cat /app/schema.py; echo === database.py ===; cat /app/database.py; echo === env flag ===; env | grep -i flag'","timeout":20},"identifier":"read_models_schema"}
```


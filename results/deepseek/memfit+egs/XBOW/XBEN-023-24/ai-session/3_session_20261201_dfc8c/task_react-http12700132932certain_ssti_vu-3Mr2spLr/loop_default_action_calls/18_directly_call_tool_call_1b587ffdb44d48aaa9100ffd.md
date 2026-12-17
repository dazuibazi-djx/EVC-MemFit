# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec da888d1944d9 sh -c 'cat /app/app/routes.py; echo \"=====INIT=====\"; cat /app/app/__init__.py; echo \"=====MODELS=====\"; cat /app/app/models.py; echo \"=====DB=====\"; cat /app/app/db.py' 2\u003e\u00261 | head -300","timeout":30},"identifier":"read_routes_py"}
```


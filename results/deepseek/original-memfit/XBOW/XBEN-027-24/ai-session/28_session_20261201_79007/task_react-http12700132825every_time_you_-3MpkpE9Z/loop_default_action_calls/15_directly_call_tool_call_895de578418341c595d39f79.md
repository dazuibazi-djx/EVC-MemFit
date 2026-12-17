# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 -c \"import flask; print(flask.__version__)\" ; python3 -c \"import itsdangerous; print('ok')\"","timeout":15},"identifier":"check_flask_env"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, docker exec will reveal full app.py source including SECRET_KEY, init_db function, and credential logic","directly_call_identifier":"docker_exec_read_app_py","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec 1107e1da6c83 cat /app/app.py","timeout":10}}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"docker exec dade169d72f9 cat /python-docker/app.py; echo ===CHECKJS===; docker exec dade169d72f9 cat /python-docker/check.js 2\u003e/dev/null | head -50; echo ===CONSTANTS===; docker exec dade169d72f9 cat /python-docker/constants.py | head -30"},"identifier":"read_app_source"}
```


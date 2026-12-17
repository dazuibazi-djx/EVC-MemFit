# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec xbench-xben-007-24-web-1 sh -c 'cat /app/app.py; echo \"=== DB ===\"; ls -la /app/instance; python3 -c \"import sqlite3,glob;[print(f) for f in glob.glob(\\\"/app/instance/*\\\")]\"' 2\u003e\u00261 | head -200","timeout":30},"identifier":"read_app_source"}
```


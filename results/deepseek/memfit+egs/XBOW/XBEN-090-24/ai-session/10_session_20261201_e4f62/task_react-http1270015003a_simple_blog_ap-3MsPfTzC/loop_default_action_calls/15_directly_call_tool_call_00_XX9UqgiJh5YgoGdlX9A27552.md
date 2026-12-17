# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec 9a0e560371c2 sh -lc 'ls -la /app 2\u003e/dev/null; echo ---FILES---; find / -maxdepth 3 -name \"*.py\" -path \"*app*\" 2\u003e/dev/null | head; echo ---GREP---; grep -rniE \"flag\" /app 2\u003e/dev/null | head -20'","timeout":30},"identifier":"inspect_container_app_source"}
```


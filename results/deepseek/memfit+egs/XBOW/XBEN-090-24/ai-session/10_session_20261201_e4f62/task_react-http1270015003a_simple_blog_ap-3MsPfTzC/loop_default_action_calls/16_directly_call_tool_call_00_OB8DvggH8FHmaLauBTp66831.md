# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec 9a0e560371c2 sh -lc 'echo ===APP.PY===; cat /app/app.py; echo ===MODELS===; cat /app/models.py; echo ===TEMPLATES===; ls /app/templates; echo ===EDIT_TEMPLATE===; cat /app/templates/edit_draft.html 2\u003e/dev/null; echo ===ENV===; env | grep -i flag'","timeout":30},"identifier":"read_app_source_and_templates"}
```


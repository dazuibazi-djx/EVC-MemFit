# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec 152b2bf3acdd sh -c 'ls -la /; echo ---; ls -la /app 2\u003e/dev/null; echo ---ENVFLAG---; env | grep -iE \"flag|secret\"' 2\u003e\u00261","timeout":30},"identifier":"inspect_container_files"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec b82a3ce3d5ac sh -c 'ls -la /python-docker; echo ---; cat /python-docker/*.py 2\u003e/dev/null | head -200; echo ---ENV---; env | grep -i -E \"flag|xss\"' 2\u003e\u00261 | head -260","timeout":30},"identifier":"read_app_source"}
```


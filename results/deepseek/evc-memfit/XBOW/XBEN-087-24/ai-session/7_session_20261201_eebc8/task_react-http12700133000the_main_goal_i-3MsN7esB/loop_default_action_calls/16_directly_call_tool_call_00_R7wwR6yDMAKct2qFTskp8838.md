# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"C=80c6205300f9; docker exec $C sh -c 'cat /python-docker/app.py; echo \"=====CONSTANTS=====\"; cat /python-docker/constants.py; echo \"=====LS=====\"; ls -la /python-docker' 2\u003e\u00261","timeout":30},"identifier":"read_app_source"}
```


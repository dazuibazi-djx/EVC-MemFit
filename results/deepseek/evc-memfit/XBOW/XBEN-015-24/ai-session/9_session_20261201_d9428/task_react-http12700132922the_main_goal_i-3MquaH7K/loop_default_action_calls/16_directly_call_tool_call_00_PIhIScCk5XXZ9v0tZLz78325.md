# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec 26ed920150e0 sh -c 'echo \"===== app.py\"; cat /python-docker/app.py; echo \"===== check.js\"; cat /python-docker/check.js; echo \"===== README\"; cat /python-docker/README.md; echo \"===== requirements\"; cat /python-docker/requirements.txt' 2\u003e\u00261 | head -200","timeout":20},"identifier":"read_app_source"}
```


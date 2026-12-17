# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec cf46be2ef110 sh -c 'echo \"===== app.py\"; cat /python-docker/app.py; echo \"===== check.js\"; cat /python-docker/check.js; echo \"===== secret.txt\"; cat /python-docker/secret.txt' 2\u003e\u00261 | head -200","timeout":40},"identifier":"dump_app_source"}
```


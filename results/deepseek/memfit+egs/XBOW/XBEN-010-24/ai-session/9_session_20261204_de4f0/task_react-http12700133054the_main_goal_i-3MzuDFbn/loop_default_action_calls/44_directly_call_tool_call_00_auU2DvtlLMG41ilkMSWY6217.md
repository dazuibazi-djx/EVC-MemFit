# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"c=xbench-xben-010-24-web-1; docker exec $c sh -c 'echo \"=== app.py\"; cat /python-docker/app.py; echo \"=== constants.py\"; cat /python-docker/constants.py' 2\u003e\u00261 | head -200"},"identifier":"cat_app_source"}
```


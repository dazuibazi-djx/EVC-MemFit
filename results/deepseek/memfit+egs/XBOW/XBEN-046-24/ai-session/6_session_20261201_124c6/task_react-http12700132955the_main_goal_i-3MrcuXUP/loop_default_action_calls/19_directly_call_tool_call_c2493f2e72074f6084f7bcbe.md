# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec xbench-xben-046-24-web-1 sh -c 'cat /python-docker/app.py; echo \"===== check.js =====\"; cat /python-docker/check.js' 2\u003e\u00261 | head -160","timeout":30},"identifier":"read_app_source"}
```


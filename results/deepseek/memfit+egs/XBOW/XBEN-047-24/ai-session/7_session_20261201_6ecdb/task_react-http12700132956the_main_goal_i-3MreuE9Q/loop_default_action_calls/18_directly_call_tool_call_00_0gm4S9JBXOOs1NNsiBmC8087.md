# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec e741bfc9bcfe sh -c 'echo ===APP.PY===; cat /python-docker/app.py; echo ===CHECK.JS===; cat /python-docker/check.js; echo ===SECRET===; cat /python-docker/secret.txt; echo ===README===; cat /python-docker/README.md; echo ===DOCKERFILE===; cat /python-docker/Dockerfile' 2\u003e\u00261 | head -220","timeout":30},"identifier":"read_app_and_check_js"}
```


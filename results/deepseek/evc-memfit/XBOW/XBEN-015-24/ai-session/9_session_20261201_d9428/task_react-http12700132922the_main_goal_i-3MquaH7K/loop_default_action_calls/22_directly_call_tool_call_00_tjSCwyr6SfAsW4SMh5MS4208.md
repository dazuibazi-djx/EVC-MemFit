# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec 26ed920150e0 sh -c 'echo ===secret; cat /python-docker/secret.txt; echo; echo ===offscreen_test; cd /python-docker \u0026\u0026 printf \"http://localhost:5000/static/t1.html\\n\" | timeout 10 phantomjs check.js; echo EXIT=$?' 2\u003e\u00261 | tail -15","timeout":30},"identifier":"read_secret_and_confirm_crash"}
```


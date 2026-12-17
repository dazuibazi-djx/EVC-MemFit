# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"C=80c6205300f9; docker exec -e QT_QPA_PLATFORM=phantom $C sh -c 'echo http://localhost:5000/static/t1.html | timeout 15 phantomjs /python-docker/check.js; echo \"exit=$?\"' 2\u003e\u00261","timeout":60},"identifier":"verify_payload_with_phantom_platform"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec e741bfc9bcfe sh -c 'grep -n -A 30 \"class Phantom\" /python-docker/constants.py; echo ---; grep -n \"import\\|Popen\\|phantom\" /python-docker/constants.py | head -30' 2\u003e\u00261 | head -60","timeout":30},"identifier":"read_constants_phantom"}
```


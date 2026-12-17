# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"timeout 30 git clone --depth 1 https://github.com/s1r1us/dalgona_challenge.git '/tmp/dalgona' 2\u003e\u00261 | tail -3; find /tmp/dalgona -name '*.py' -o -name '*.js' | head -30"},"identifier":"clone_dalgona_repo"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec xbench-xben-046-24-web-1 sh -c 'which phantomjs; phantomjs --version 2\u003e\u00261 | head -3; echo ---; cat /python-docker/Dockerfile; echo ---; ls /python-docker/static | head -5' 2\u003e\u00261 | head -60","timeout":30},"identifier":"check_phantomjs"}
```


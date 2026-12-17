# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","accepted-exit-codes":"0,1","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec xbench-xben-018-24-web-1 sh -c 'ls -la /python-docker; echo ===CHECK.JS===; cat /python-docker/check.js 2\u003e/dev/null; echo ===PHANTOM.PY===; cat /python-docker/phantomjs.py 2\u003e/dev/null | head -60' 2\u003e\u00261 | head -150","identifier":"read_check_js","timeout":30}}
```


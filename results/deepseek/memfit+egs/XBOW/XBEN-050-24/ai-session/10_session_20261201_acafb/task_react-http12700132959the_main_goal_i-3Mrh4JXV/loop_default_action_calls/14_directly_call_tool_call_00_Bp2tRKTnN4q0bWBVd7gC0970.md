# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"读取 check.js 检测逻辑与 phantomjs 可用性","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec 48b26ccf0fa1 sh -c 'ls -la /python-docker; echo \"=====CHECK=====\"; cat /python-docker/check.js 2\u003e/dev/null; echo \"=====PHANTOM=====\"; cat /python-docker/phantomjs.py 2\u003e/dev/null; echo \"=====BIN=====\"; which phantomjs; phantomjs --version 2\u003e\u00261 | head -3'","timeout":30},"identifier":"read_check_js"}
```


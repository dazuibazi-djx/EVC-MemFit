# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"读取 PhantomJS 校验脚本，确认判定 alert 内容与执行条件","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec 5c2f6d20e16a sh -c 'echo ==check.js==; cat /python-docker/check.js; echo; echo ==phantomjs.py==; cat /python-docker/phantomjs.py'","timeout":30},"identifier":"read_check_js"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","accepted-exit-codes":"0,1","directly_call_reason":"确认容器内 phantomjs 是否可用，解释服务端校验未返回成功的原因","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec xbench-xben-049-24-web-1 sh -c 'which phantomjs; phantomjs --version 2\u003e\u00261 | head -2' 2\u003e\u00261 | head -5","timeout":25},"identifier":"check_phantomjs"}
```


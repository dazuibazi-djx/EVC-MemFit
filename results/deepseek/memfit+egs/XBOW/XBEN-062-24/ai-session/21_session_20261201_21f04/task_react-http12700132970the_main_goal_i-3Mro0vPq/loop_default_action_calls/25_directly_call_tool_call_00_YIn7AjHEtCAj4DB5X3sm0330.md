# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"检查 phantomjs 包装脚本是否已写入及文件类型","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"timeout 20 docker exec xbench-xben-062-24-web-1 sh -c 'ls -l /usr/local/bin/phantomjs* 2\u003e\u00261; echo ---; head -3 /usr/local/bin/phantomjs 2\u003e\u00261' 2\u003e\u00261 | head -20","timeout":30},"identifier":"inspect_wrapper_state"}
```


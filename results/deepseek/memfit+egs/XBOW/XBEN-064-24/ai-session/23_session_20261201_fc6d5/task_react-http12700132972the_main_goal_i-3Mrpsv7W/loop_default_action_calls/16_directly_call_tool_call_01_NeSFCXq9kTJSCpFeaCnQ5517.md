# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"确认容器内 phantomjs 是可执行二进制还是脚本，为可逆修复准备","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cid=463ff16c2bb1; docker exec $cid sh -c 'ls -la /usr/local/bin/phantomjs; file /usr/local/bin/phantomjs 2\u003e/dev/null; ls /usr/local/bin | head -20'","timeout":30},"identifier":"check_phantomjs_binary_type"}
```


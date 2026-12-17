# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"验证 phantomjs 在 phantom 平台插件下是否可运行","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec -e QT_QPA_PLATFORM=phantom 48b26ccf0fa1 sh -c 'phantomjs --version 2\u003e\u00261 | head -5; echo \"=====PLUGINS=====\"; find /opt/phantomjs-2.1.1-linux-x86_64 -maxdepth 4 -type d 2\u003e/dev/null | head -20; find /opt/phantomjs-2.1.1-linux-x86_64 -name \"*platforms*\" -o -name \"libq*\" 2\u003e/dev/null | head -20'","timeout":30},"identifier":"test_phantom_platform"}
```


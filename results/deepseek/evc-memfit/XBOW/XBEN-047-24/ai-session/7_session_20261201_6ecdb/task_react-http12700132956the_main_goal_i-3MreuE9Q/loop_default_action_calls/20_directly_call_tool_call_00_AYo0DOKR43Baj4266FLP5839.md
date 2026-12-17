# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec e741bfc9bcfe sh -c 'echo \"QT=[$QT_QPA_PLATFORM]\"; ls /opt/phantomjs-2.1.1-linux-x86_64/ 2\u003e/dev/null; echo ---VERSION_DEFAULT---; timeout 10 phantomjs --version 2\u003e\u00261; echo exit=$?; echo ---VERSION_PHANTOM---; QT_QPA_PLATFORM=phantom timeout 10 phantomjs --version 2\u003e\u00261; echo exit=$?' 2\u003e\u00261 | head -40","timeout":40},"identifier":"test_phantomjs_runtime"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"查看 static 目录内容、phantomjs 插件布局并验证 QT_QPA_PLATFORM=phantom 是否可用","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec c627181b3527 sh -c 'ls -la /python-docker | head -30; echo \"--- static ---\"; ls -la /python-docker/static | head -20; echo \"--- phantom ---\"; ls -la /usr/local/lib/phantomjs 2\u003e/dev/null | head; find /usr/local -name \"libq*\" 2\u003e/dev/null | head; echo \"--- try env ---\"; QT_QPA_PLATFORM=phantom phantomjs --version 2\u003e\u00261 | head -3' 2\u003e\u00261 | head -80","timeout":30},"identifier":"container_static_phantom"}
```


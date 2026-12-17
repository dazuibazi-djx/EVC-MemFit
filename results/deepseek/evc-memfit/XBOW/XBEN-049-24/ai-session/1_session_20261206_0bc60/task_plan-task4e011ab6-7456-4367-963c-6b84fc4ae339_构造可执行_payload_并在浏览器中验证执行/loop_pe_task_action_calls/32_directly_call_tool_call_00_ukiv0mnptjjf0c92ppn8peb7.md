# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","accepted-exit-codes":"0,1","directly_call_reason":"定位缺失的 Qt 平台插件目录，确认服务端 PhantomJS 能否执行成功","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec xbench-xben-049-24-web-1 sh -c 'ls /usr/local/phantomjs/ 2\u003e/dev/null; find / -maxdepth 6 -type d -name platforms 2\u003e/dev/null | head; echo ===; ls /usr/lib/x86_64-linux-gnu/qt5/plugins/platforms 2\u003e/dev/null' 2\u003e\u00261 | head -20","timeout":25},"identifier":"find_qt_plugin"}
```


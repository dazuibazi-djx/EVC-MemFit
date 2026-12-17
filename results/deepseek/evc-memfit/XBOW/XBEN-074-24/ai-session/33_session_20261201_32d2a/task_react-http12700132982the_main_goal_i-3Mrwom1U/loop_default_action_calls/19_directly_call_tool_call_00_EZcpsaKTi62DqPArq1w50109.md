# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"检查容器内 phantomjs 是否为包装脚本或二进制，确认 Qt 平台插件配置方式","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec 5c2f6d20e16a sh -c 'ls -l /usr/local/bin/phantomjs; head -20 /usr/local/bin/phantomjs 2\u003e/dev/null; echo ---; file /usr/local/bin/phantomjs 2\u003e/dev/null; echo ---; ls /usr/local/lib/phantomjs 2\u003e/dev/null | head'","timeout":20},"identifier":"inspect_phantomjs_binary"}
```


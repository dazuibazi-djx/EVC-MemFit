# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证容器内phantomjs是否可用以解释Failed空响应

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 确认phantomjs二进制是否存在及版本","directly_call_identifier":"check_phantomjs_availability","directly_call_tool_name":"bash","directly_call_tool_params":"{\"command\":\"docker exec 26a2f6fa8097 sh -c 'which phantomjs 2\u003e/dev/null || echo NOT_FOUND; phantomjs --version 2\u003e/dev/null || echo CANNOT_RUN; ls /usr/local/bin/phantom* /usr/bin/phantom* 2\u003e/dev/null || echo NO_BINARY' 2\u003e/dev/null\",\"timeout\":10}","human_readable_thought":"验证容器内phantomjs是否可用以解释Failed空响应","identifier":"check_phantomjs_container","next_movements":[{"content":"检查容器内phantomjs二进制是否安装可用，解释所有payload返回Failed空结果的原因","id":"check_phantomjs_binary","op":"add"}],"server_name":""}
```


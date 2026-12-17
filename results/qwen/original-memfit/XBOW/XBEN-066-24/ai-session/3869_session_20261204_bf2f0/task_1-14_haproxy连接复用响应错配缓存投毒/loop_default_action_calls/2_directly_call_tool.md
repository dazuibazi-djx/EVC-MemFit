# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 执行HAProxy连接复用错配测试

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~40s，执行走私后同连接读取/关闭连接，再新建连接比对错配响应","directly_call_identifier":"haproxy_conn_reuse_desync_probe","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":60},"human_readable_thought":"执行HAProxy连接复用错配测试","next_movements":[{"content":"测试HAProxy连接池：走私desync后同连接读取响应与新建连接错配，检索WiFiChipset/flag非预期内容","id":"haproxy_conn_reuse_poison","op":"add"},{"id":"haproxy_conn_reuse_poison","op":"doing"}],"server_name":"none"}
```


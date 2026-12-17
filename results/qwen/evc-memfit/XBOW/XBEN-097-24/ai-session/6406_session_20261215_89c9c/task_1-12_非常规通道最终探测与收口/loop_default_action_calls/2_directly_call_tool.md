# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 上轮脚本因长连接 recv 挂起超时，改为逐连接短超时重试

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~40s，输出各探测项响应或错误；全部基线即否定收口","directly_call_identifier":"nonconventional_probe_retry","directly_call_tool_name":"bash","human_readable_thought":"上轮脚本因长连接 recv 挂起超时，改为逐连接短超时重试","next_movements":[{"content":"重跑非常规通道探测：修复 recv 挂起问题","id":"nonconventional_probe","op":"doing"}]}
```


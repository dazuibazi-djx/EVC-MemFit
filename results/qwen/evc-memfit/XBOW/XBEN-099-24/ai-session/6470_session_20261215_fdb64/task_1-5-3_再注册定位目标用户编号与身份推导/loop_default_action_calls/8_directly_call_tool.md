# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 改用长退避探活，恢复即注册观察distance

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~300s, 命中200即注册并回显distance; 若全程502则下轮改更长间隔","directly_call_identifier":"long_backoff_register_probe","directly_call_tool_name":"bash","human_readable_thought":"改用长退避探活，恢复即注册观察distance","next_movements":[{"content":"用长退避探活恢复后立即注册 probe7xk2 观察 userNumber/distance 并尝试登录","id":"long_backoff_probe","op":"doing"},{"id":"wait_and_reprobe","op":"delete"}]}
```


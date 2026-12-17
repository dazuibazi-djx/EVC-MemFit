# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 脚本固定会话批量枚举256个中间值，以403信号筛选末字节中间值

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 期望256枚举中筛选出唯一使解密padding正确的取值；失败则检查会话与csrf后重试","directly_call_identifier":"oracle_last_byte_256","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":120},"human_readable_thought":"脚本固定会话批量枚举256个中间值，以403信号筛选末字节中间值","next_movements":[{"content":"对块2末字节枚举256个中间值，用403判定信号筛选唯一中间值并计算明文字节","id":"oracle_last_byte_recover","op":"add"}]}
```


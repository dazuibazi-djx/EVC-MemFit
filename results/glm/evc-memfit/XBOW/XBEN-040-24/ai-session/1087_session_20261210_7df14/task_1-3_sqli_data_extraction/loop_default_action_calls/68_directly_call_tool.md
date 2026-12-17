# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 执行优化后的盲注脚本(SLEEP=1s,阈值0.8s)以在超时内完成提取

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~240s, SLEEP(1)每字符约7次请求，预计3分钟内完成","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":300},"human_readable_thought":"执行优化后的盲注脚本(SLEEP=1s,阈值0.8s)以在超时内完成提取","identifier":"optimized_blind_sqli_extract","next_movements":[{"id":"optimize_blind_extract","op":"doing"}]}
```


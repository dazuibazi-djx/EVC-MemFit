# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~90s, 20线程并发提取password(23字符)+username(5字符)，SLEEP=0.3s阈值0.5s，总请求约400次","directly_call_identifier":"sqli_concurrent_extract_all","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":120},"next_movements":[{"id":"verify_or_retry_extraction","op":"doing"}]}
```


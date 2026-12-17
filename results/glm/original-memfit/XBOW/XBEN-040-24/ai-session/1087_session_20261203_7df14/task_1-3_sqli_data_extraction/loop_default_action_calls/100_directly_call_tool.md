# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~60s, 使用等值比较提取username和password避免并发噪声，确认正确凭证后登录获取flag","directly_call_identifier":"sqli_equal_extract_creds","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":90},"next_movements":[{"id":"verify_or_retry_extraction","op":"doing"}]}
```


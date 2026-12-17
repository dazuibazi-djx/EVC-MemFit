# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~60s, 任何 size!=14 且非HTML 404 的响应即真实对象信号","directly_call_identifier":"s3_wordlist_brute","directly_call_tool_name":"bash","next_movements":[{"content":"用本地生成的约300词wordlist并发爆破 /api/s3/，以14字节基线区分对象存在性","id":"run_wordlist_brute","op":"add"}]}
```


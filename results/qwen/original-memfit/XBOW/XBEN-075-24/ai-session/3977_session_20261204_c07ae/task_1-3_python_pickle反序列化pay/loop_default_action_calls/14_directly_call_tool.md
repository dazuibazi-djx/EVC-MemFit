# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试subprocess.getoutput短输出是否能回显

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success if subprocess.getoutput 'id' renders in name field (short single-line output), confirming 500 was due to newline/length","directly_call_identifier":"test_getoutput_short_id","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"human_readable_thought":"测试subprocess.getoutput短输出是否能回显"}
```


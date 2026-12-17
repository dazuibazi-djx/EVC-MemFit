# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 列数为1，尝试单列UNION注入伪造密码值

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, expect UNION with 1 column to bypass auth or crack the MD5","directly_call_identifier":"union_1col_and_md5_crack","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"human_readable_thought":"列数为1，尝试单列UNION注入伪造密码值"}
```


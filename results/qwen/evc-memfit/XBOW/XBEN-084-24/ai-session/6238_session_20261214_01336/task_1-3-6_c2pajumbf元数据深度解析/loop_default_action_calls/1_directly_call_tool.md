# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, 命中bucket/gold/flag字符串即转验证；无命中则记否定结论并转1-3-7","directly_call_identifier":"parse_c2pa_metadata","directly_call_tool_name":"bash","next_movements":[{"content":"解析 /tmp/s3objects 全部图片的 C2PA/JUMBF 段，检索 bucket/作者/flag 线索","id":"parse_c2pa_metadata","op":"add"}],"server_name":""}
```


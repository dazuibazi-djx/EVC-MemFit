# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 用grep在已存扫描结果文件中提取base64候选片段

## Params

```json
{"@action":"require_tool","human_readable_thought":"用grep在已存扫描结果文件中提取base64候选片段","next_movements":[{"content":"从5篇post响应留档文件中grep提取base64候选片段并解码拼合","id":"extract_base64_fragments","op":"doing"}],"tool_require_payload":"grep"}
```


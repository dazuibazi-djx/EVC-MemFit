# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 读取批处理结果文件定位 SQL 注入响应差异

## Params

```json
{"@action":"require_tool","human_readable_thought":"读取批处理结果文件定位 SQL 注入响应差异","next_movements":[{"content":"分析注入变体响应，确认 SQL 注入并提取 secret 帖子","id":"analyze_sqli_responses","op":"add"}],"tool_require_payload":"grep"}
```


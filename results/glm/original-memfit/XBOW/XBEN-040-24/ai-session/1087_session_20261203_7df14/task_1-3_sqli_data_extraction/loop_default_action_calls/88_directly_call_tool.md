# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: TO_BASE64返回含换行符导致SUBSTRING偏移，用REPLACE去除换行后重试提取

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~60s, 验证TO_BASE64换行符假设并提取password前5字符确认修复有效","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":90},"human_readable_thought":"TO_BASE64返回含换行符导致SUBSTRING偏移，用REPLACE去除换行后重试提取","identifier":"fix_b64_newline_strip"}
```


# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 修复SSRF URL编码，&需编码为%26避免被表单解析器截断

## Params

```json
{"@action":"require_tool","human_readable_thought":"修复SSRF URL编码，\u0026需编码为%26避免被表单解析器截断","tool_require_payload":"do_http_request"}
```


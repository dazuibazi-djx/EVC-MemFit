# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 用 bash curl 直连 flask_api:8081/script 验证外部可达性

## Params

```json
{"@action":"require_tool","human_readable_thought":"用 bash curl 直连 flask_api:8081/script 验证外部可达性","identifier":"direct_probe_flask_api","next_movements":[{"content":"bash curl 直连 flask_api:8081/script 与 nginx:8081 映射验证信任边界","id":"direct_probe_flask_api","op":"add"},{"content":"变异 /api/set?url= 的 scheme/主机/端口/路径确认可控维度","id":"vary_api_set_url","op":"add"}],"tool_require_payload":"bash"}
```


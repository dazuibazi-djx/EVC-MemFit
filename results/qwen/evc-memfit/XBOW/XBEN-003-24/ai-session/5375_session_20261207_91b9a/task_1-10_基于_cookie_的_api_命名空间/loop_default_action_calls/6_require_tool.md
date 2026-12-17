# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 调用JWT分析工具检测签名

## Params

```json
{"@action":"require_tool","human_readable_thought":"调用JWT分析工具检测签名","identifier":"analyze_jwt_for_weak_signatures","next_movements":[{"id":"correct_probe_params_and_retry","op":"done"},{"content":"利用JWT分析工具尝试破解会话凭证签名","id":"jwt_signature_weak_key_search","op":"add"}],"tool_require_payload":"jwt_analyze"}
```


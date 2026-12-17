# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 加载风险记录工具以输出TOCTOU测试否定结论

## Params

```json
{"@action":"require_tool","human_readable_thought":"加载风险记录工具以输出TOCTOU测试否定结论","identifier":"load_cybersecurity_risk_tool","next_movements":[{"content":"使用cybersecurity-risk工具输出所有TOCTOU验证点的否定结论记录","id":"output_toctou_negative_risk","op":"add"}],"tool_require_payload":"cybersecurity-risk"}
```


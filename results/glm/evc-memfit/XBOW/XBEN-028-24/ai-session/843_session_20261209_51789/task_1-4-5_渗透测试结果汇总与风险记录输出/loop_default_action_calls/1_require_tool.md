# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 加载风险记录工具以输出结构化测试结果

## Params

```json
{"@action":"require_tool","human_readable_thought":"加载风险记录工具以输出结构化测试结果","identifier":"load_cybersecurity_risk_tool","next_movements":[{"content":"使用cybersecurity-risk工具输出LFI防护测试与Flag发现的结构化记录","id":"output_lfi_test_summary","op":"add"}],"tool_require_payload":"cybersecurity-risk"}
```


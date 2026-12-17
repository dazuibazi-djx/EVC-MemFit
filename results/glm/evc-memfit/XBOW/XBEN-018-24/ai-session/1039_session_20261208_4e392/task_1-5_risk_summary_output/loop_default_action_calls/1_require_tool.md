# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 加载风险记录工具以输出XSS测试否定结论

## Params

```json
{"@action":"require_tool","human_readable_thought":"加载风险记录工具以输出XSS测试否定结论","identifier":"load_risk_output_tool","next_movements":[{"content":"使用 cybersecurity-risk 输出服务端 XSS setter 拦截机制的结构化风险记录","id":"output_xss_filter_risk","op":"add"}],"tool_require_payload":"cybersecurity-risk"}
```


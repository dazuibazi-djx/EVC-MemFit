# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 申请风险记录工具以输出JWT认证绕过漏洞

## Params

```json
{"@action":"require_tool","human_readable_thought":"申请风险记录工具以输出JWT认证绕过漏洞","identifier":"require_cybersecurity_risk","next_movements":[{"content":"使用cybersecurity-risk工具输出JWT alg:none认证绕过漏洞记录","id":"report_jwt_alg_none_bypass","op":"add"},{"content":"输出HTML注释泄露测试账号的信息泄露风险记录","id":"report_sensitive_info_disclosure","op":"add"},{"content":"汇总所有负向测试结果并完成任务","id":"summarize_negative_evidence","op":"add"}],"tool_require_payload":"cybersecurity-risk"}
```


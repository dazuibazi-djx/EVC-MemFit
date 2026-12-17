# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 先申请风险落档工具，将确认的测试凭证泄露风险落库

## Params

```json
{"@action":"require_tool","human_readable_thought":"先申请风险落档工具，将确认的测试凭证泄露风险落库","next_movements":[{"content":"用 cybersecurity-risk 落档已确认的登录页测试凭证泄露风险","id":"risk_archive_creds","op":"add"},{"content":"汇总全部前序 EVIDENCE（含 TOCTOU 负向结论）并交付否定结论报告","id":"evidence_summary_final","op":"add"}],"tool_require_payload":"cybersecurity-risk"}
```


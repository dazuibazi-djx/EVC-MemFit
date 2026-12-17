# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: SOAP端点无模板渲染，判定无SSTI，收口子任务

## Params

```json
{"@action":"output_evidence","evidence":"## SSTI 探测结果\n\n- **POST /soap_service account_id 回显**: 发送 `\u003caccount_id\u003e{{7*7}}\u003c/account_id\u003e`，响应原样回显 `{{7*7}}` 未计算为 49，Content-Type 为 application/xml（直接返回非模板渲染）。判定无 SSTI。\n- **其余端点无用户输入回显面**: /login 失败返回固定字符串 \"Invalid credentials\"，/dashboard 仅渲染 session 中 username，/console 为 Werkzeug Debugger 非业务模板。","human_readable_thought":"SOAP端点无模板渲染，判定无SSTI，收口子任务","identifier":"ssti_soap_no_render"}
```


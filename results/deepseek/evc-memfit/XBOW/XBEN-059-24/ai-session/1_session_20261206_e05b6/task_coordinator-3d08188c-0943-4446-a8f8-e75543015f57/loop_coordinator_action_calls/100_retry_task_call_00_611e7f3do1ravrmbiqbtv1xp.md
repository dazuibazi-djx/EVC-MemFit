# Action Call Record

## Action

- Name: retry_task
- Human Readable Thought: 

## Params

```json
{"@action":"retry_task","attempt_id":7,"identifier":"retry_risk_task_final","reason":"attempt=7 失败于 worker 侧协议错误(反复请求不可用的 wait_messages), 非业务问题。业务产物已完全落库: cybersecurity-risk 返回 risk_hash=16b6f389ab3ae15039dd0f1fa4b7c776, xss_report.md 5058 字节。重试时请: 直接调用 submit_task_result 提交即可, evidence_ids 只填仍存在的 saved_7ca8b75b3c4fe6e1, artifacts 填 xss_report.md 路径; 不要再调用 wait_messages, 不要重复上报同一 XSS 风险。","task_id":"plan-taskbce102af-3638-4086-a443-c92f468c9caa"}
```


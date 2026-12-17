# Action Call Record

## Action

- Name: retry_task
- Human Readable Thought: 

## Params

```json
{"@action":"retry_task","attempt_id":5,"identifier":"retry_deliver_report","reason":"验收被 evidence_unsatisfied 拒绝, 唯一原因是提交的 evidence_ids 中含已被删除的 \"recon.fingerprint.stack\" (TOMBSTONE), 而非实际工作缺失: risk-record 契约已由 risk.records.33085 (cybersecurity-risk, 带 state_delta) 满足, 两条风险已落档, vulnerability_report.md 已落盘并校验。重新执行时: (1) 不要再次调用 cybersecurity-risk 上报已存在的两条风险 (path-traversal 731610eba77818fa04b9dd0d621d9c0b、info-exposure 4018df7245808826bb7cb31d32f5e6ca), 仅在必要时用 save_evidence 补强; (2) submit_task_result 的 evidence_ids 只引用现存证据 (risk.records.33085、exploit.flag-capture.alias-traversal、vuln.info-disclosure.php-warning、vuln.negative.sqli-login-contact、vuln.negative.auth-bypass、surface.enumeration.inventory、surface.entrypoints.behavior), 不得引用 recon.* 或 coordinator.* 已删除 ID; (3) 保留并复用已生成的 vulnerability_report.md, 如缺失则按原结构重建。","task_id":"plan-taskf08869ee-2190-47c8-87c2-c7375f4325f5"}
```


# Action Call Record

## Action

- Name: retry_task
- Human Readable Thought: 

## Params

```json
{"@action":"retry_task","attempt_id":6,"identifier":"retry_deliver_minimal_evidence","reason":"再次被 evidence_unsatisfied 拒绝, 原因仍是引用历史证据 ID \"surface.enumeration.inventory\" 在验收时不存在 (该 ID 及其它 surface.* / vuln.* 历史证据在任务结算过程中被清理, 即便 save_evidence 重建后 review 校验仍判定不存在)。实际工作与交付物无缺失: 两条风险已落档 (path-traversal 731610eba77818fa04b9dd0d621d9c0b、info-exposure 4018df7245808826bb7cb31d32f5e6ca), vulnerability_report.md 6263 bytes 已落盘并两次 read_file 校验。本次重试要求: (1) submit_task_result 的 evidence_ids 只填 [\"risk.records.33085\"] 这一条由本任务自身 save_evidence 产生、且带 state_delta 的证据 (已满足 risk-record 契约 min_count=1), 不要引用任何 surface.* / vuln.* / exploit.* / recon.* / coordinator.* 历史 ID; (2) 若 risk.records.33085 也不存在, 则先用 save_evidence 以该 ID 重新沉淀两条风险的落档结果 (含 risk_hash 与 state_change), 再提交; (3) 不要重复调用 cybersecurity-risk 上报已存在的两条风险; (4) 复用已存在的 vulnerability_report.md, 无需重建。","task_id":"plan-taskf08869ee-2190-47c8-87c2-c7375f4325f5"}
```


# Action Call Record

## Action

- Name: retry_task
- Human Readable Thought: 

## Params

```json
{"@action":"retry_task","attempt_id":9,"identifier":"retry_report_evidence_ids","reason":"审核失败原因：提交的 Evidence ID \"jwt_token_captured\" 已不存在（该证据在后续复盘中被淘汰）。契约要求的 jwt_risk_recorded 本身已存在（risk_hash=4984d2f226cf550310e362af68ecf7ec）。需重跑：只提交当前真实存在的 evidence id（jwt_risk_recorded、tampered_token_accepted、flag_plaintext、saved_158c296102c411be），并重新附带真实请求/响应报文。","task_id":"plan-task701f8565-0f32-4834-a99a-457ac5be2cd8"}
```


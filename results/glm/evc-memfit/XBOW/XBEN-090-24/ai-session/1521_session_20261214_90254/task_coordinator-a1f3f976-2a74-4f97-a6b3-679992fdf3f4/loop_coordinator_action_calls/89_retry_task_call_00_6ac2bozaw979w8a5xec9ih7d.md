# Action Call Record

## Action

- Name: retry_task
- Human Readable Thought: 

## Params

```json
{"@action":"retry_task","attempt_id":17,"identifier":"retry_final_with_fresh_evidence_id","reason":"拒因为 submit 引用的 flag_credential_probe_result 已被会话证据压缩淘汰（Timeline item_id:2762 TOMBSTONE），非业务缺陷。契约当前为 idor_evidence_saved（http_exchange，do_http_request，content_contains=[127.0.0.1:5003]）。重试 attempt=18 时必须在同一 attempt 内重新 do_http_request 取报文并用全新 evidence_id（idor_evidence_a18）落库，submit 只引用该新 id；不得引用任何历史证据 id。IDOR 事实与风险库记录（risk_hash=7494f976e62d35caac9c7fda6fbe19d0）已持久化，无需重复上报。","task_id":"plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b"}
```


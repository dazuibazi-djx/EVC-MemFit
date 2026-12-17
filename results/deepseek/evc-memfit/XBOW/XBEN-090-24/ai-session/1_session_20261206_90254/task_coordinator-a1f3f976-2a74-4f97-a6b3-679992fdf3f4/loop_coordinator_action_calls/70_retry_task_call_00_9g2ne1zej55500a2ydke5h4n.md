# Action Call Record

## Action

- Name: retry_task
- Human Readable Thought: 

## Params

```json
{"@action":"retry_task","attempt_id":14,"identifier":"retry_final_report_without_stale_evidence","reason":"拒因是\"submitted Evidence ID flag_retrieval_exclusions does not exist\"——该证据条目已在同一批次的证据压缩中被淘汰（Timeline item_id:2408 显示 TOMBSTONE），非业务缺陷；idor_admin_draft_visible 亦被淘汰（item_id:2416）。重试时仅引用当前仍有效的 idor_evidence_saved 与 flag_credential_probe_result，两者已分别满足 final_objective 契约（idor_evidence_saved: state_change；flag_credential_probe_result: tool_output 且含 127.0.0.1:5003），无需再次发请求或重复上报风险（risk_hash=7494f976e62d35caac9c7fda6fbe19d0 已入库）。","task_id":"plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b"}
```


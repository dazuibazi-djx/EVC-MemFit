# Action Call Record

## Action

- Name: retry_task
- Human Readable Thought: 

## Params

```json
{"@action":"retry_task","attempt_id":5,"identifier":"retry_recon_attempt6_clean_evidence_ids","reason":"本轮失败原因已定位：evidence store 已把 recon-login-session 与 recon-route-inventory 标记为 TOMBSTONE（删除），而 submit_task_result 仍把它们列进 evidence_ids，导致 \"submitted Evidence ID does not exist\"。修复方式：新尝试只提交实际存在的证据 id（recon-root），不要再引用已删除的两条 id；侦察工作本身已在前序尝试完成，本轮只需 GET http://127.0.0.1:5003/ 取一手响应、保存 recon-root（含 5003）并提交 evidence_ids=[\"recon-root\"]。","task_id":"plan-task545a1988-5e56-4f0c-bf43-1d761b6e0d43"}
```


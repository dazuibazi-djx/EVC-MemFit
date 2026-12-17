# Action Call Record

## Action

- Name: retry_task
- Human Readable Thought: 

## Params

```json
{"@action":"retry_task","attempt_id":1,"identifier":"retry_recon_missing_evidence","reason":"合同要求 domain_identified 证据（tool_names=[bash]，content_contains=[\"445\"]）未满足：原 attempt 保存的域名映射证据内容未包含 445 端口字样，无法被合同匹配。重新执行时在保存 SMB/域名证据时须同时写入 445 端口与 SMB 会话结果（name/domain/FQDN/signing），并沿用已确认的 5 台主机清单与工具链限制，避免重复全量扫描。","task_id":"plan-task4862c61c-4d21-4e5b-874e-617596a8a29f"}
```


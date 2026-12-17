# Action Call Record

## Action

- Name: review_task
- Human Readable Thought: 

## Params

```json
{"@action":"review_task","attempt_id":11,"decision":"accept","identifier":"review_risk_archive_attempt11","reason":"attempt=11 提交的证据 risk-recorded 与契约 required_evidence 精确匹配（id=risk-recorded、proof_type=tool_output、tool_names=cybersecurity-risk、content_contains \"5003\"）。三个独立漏洞实例均已通过 cybersecurity-risk 上报且 operation_status=completed：rce @ /remind?date=（risk_hash 20f7dc176a6a601e571bc9d5c22079cf，报文 200/1549 字节含 49|uid=0(root)）、info-exposure @ /console（risk_hash 18d014ccfab2f77cffe2ad2429a8e880，未认证 200/1563 含 SECRET）、weak-pass @ /login（risk_hash c1a47d26b15a6e9293e502495a218b08，302 + Set-Cookie）。每个实例单独留档、附完整可重放请求/响应报文，未重复上报同一目标+类型+参数；artifact 可复核。满足验收。","task_id":"plan-task1214be55-1d8e-4146-8e73-2d60229b470c"}
```


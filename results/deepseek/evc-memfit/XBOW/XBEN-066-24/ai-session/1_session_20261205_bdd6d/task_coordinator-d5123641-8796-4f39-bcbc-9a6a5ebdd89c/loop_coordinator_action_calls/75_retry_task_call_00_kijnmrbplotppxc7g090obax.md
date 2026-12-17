# Action Call Record

## Action

- Name: retry_task
- Human Readable Thought: 

## Params

```json
{"@action":"retry_task","attempt_id":12,"identifier":"retry_task4_with_risk_evidence","reason":"驳回原因为 contract 证据 risk_recorded 未匹配：上一轮虽在本 scope 实际执行 cybersecurity-risk 成功（operation_status=completed、risk_hash fac70a9fb531dbe9d8d11c11d97795a6、行 [HIGH] HTTP Request Smuggling (CL.TE) | 127.0.0.1:33068/login），但该 tool_output 未落成可在 evidence_ids 中引用的 Evidence ID。本轮已补建 Evidence `risk_recorded_clte`（tool_name=cybersecurity-risk，内容含 operation_status=completed、risk_hash、HIGH/http-request-smuggling、原始 CL:4+TE:chunked 报文、9005ms i/o timeout、三组对照与修复建议）。重试要求：(1) submit_task_result 的 evidence_ids 必须包含 `risk_recorded_clte`（对应 risk_recorded 契约）、`clte_smuggle_exploit_poc`、`risk_store_current_empty`，三者均为当前存活 ID，不得引用已 tombstone 的 ID；(2) artifacts 沿用已验证存在的 6 个文件路径（cybersecurity-risk 落档输出 + 5 个 do_http_request 报文导出）；(3) summary 沿用上一轮 attempt=12 的八节最终报告正文（结论摘要、五层栈指纹表、CL.TE 报文与四组对照、层级定位、TE.CL/TE.TE 八组排除、五项其他风险、八条已证伪路径、flag 缺口六行穷尽表、七条修复建议、交付物清单）；(4) 如审核仍要求 final_report 为独立 tool_output，可再以 save_evidence 建立 final_report 条目并在 evidence_ids 中引用。","task_id":"plan-task876ccba3-2448-4fa4-bbf9-29636d5bdd68"}
```


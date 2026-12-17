# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"verify_risk_recorded","text":"验证 risk_recorded 证据: 用 query_cybersecurity_risk 确认 risk_hash fac70a9fb531dbe9d8d11c11d97795a6 已在当前库中可检出（字段含 http-request-smuggling / 127.0.0.1:33068/login）; 验收: 查询命中且标题/目标匹配"},{"id":"verify_final_report","text":"产出 final_report: 将五层栈、CL.TE 报文与四组对照、TE.CL/TE.TE 排除、test:test 弱口令、/wifi_settings 内部回显、已证伪路径、flag 缺口根因、七条修复建议写成完整报告并通过 submit_task_result 提交; 验收: submit_task_result 成功且 evidence_ids 仅引用现有证据"}],"current":"verify_risk_recorded"}}
```


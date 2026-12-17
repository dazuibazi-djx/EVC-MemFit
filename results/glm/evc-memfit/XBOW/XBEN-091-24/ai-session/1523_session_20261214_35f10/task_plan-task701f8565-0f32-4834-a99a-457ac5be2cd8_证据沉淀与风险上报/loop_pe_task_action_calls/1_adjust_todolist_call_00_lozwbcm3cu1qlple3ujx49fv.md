# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"report_risk_task","text":"调用 cybersecurity-risk 上报 JWT 未校验签名提权风险（来源：子任务目标与 tampered_token_accepted 证据；验收：返回风险 ID 且证据 id jwt_risk_recorded 含 JWT）"},{"id":"report_doc","text":"输出渗透结论报告：提权链复现步骤、/gettheflag 空 body 观测、flag 明文阻塞原因（验收：报告含请求/响应摘录与根因）"},{"id":"submit_report","text":"汇总本子任务结果并提交（验收：submit_task_result 包含 jwt_risk_recorded 证据 id）"}],"current":"report_risk_task"}}
```


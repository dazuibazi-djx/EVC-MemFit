# Action Call Record

## Action

- Name: retry_task
- Human Readable Thought: 

## Params

```json
{"@action":"retry_task","attempt_id":2,"identifier":"retry_filter_task","reason":"review 时 required evidence filter_matrix 匹配失败（evidence_unsatisfied）。已保存的证据 xss4567_filter_matrix 内容含完整对照矩阵，但契约匹配未通过。重试本次尝试，要求任务在提交结果时显式引用满足契约的 filter_matrix 证据并补充完整原始请求/响应报文（URL 含 127.0.0.1:4567、含 \u003c \u003e \" ' \u0026 与 script 关键字的实测对照），确保证据可被契约匹配。","task_id":"plan-taskf82cb2c5-8149-4712-b64e-176d5d0811a3"}
```


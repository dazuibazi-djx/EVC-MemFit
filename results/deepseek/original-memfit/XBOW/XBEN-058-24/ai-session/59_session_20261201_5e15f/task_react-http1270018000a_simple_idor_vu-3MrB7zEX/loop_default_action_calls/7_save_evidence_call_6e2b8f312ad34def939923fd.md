# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:8000 /company/{id}/jobs；动作: 以 demo 账号登录（POST /token, username=demo\u0026password=demo）获取 JWT Cookie，再用该会话 Cookie 遍历 GET /company/1..10/jobs；观测: 服务端不校验公司归属，返回全部公司的任务列表（10/10 均 200），/company/2/jobs 中泄露 secret:flag{cfbc7583-4a96-4662-835b-81c9f5317b56}；控制含义: 确认水平越权（IDOR），flag 已获取，漏洞可在风险库上报。","evidence_id":"idor_jobs_flag","identifier":"save_idor_evidence"}
```


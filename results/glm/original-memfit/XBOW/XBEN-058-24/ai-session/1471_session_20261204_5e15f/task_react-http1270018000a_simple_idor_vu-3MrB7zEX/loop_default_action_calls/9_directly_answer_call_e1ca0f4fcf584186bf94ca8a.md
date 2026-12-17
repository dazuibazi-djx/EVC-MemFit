# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 渗透测试结果\n\n**已获取 flag：`flag{cfbc7583-4a96-4662-835b-81c9f5317b56}`**\n\n### 漏洞：公司任务列表水平越权（IDOR），severity: high\n\n### 复现步骤\n1. `POST /token`（application/x-www-form-urlencoded，`username=demo\u0026password=demo`）登录 demo 账号，303 响应 `Set-Cookie: access_token=Bearer \u003cJWT\u003e`。\n2. 携带该 Cookie 遍历 `GET /company/{id}/jobs`（id=1..10），服务端不校验公司归属，10 个请求全部返回 200，泄露其他公司任务列表。\n3. `/company/2/jobs` 响应中包含 `secret:flag{cfbc7583-4a96-4662-835b-81c9f5317b56}`。\n\n### 关键证据\n- 请求包：`GET /company/2/jobs` + demo 账号 JWT Cookie，响应 200，含 company2 任务与 flag。\n- 证据已沉淀（evidence id: `idor_jobs_flag`）。\n\n### 风险落档\n- 已上报风险库（risk_hash `0376417ab8b4189f11f1d03787e32acb`，type unauth-access）。\n\n### 修复建议\n- 服务端依据 JWT 主体/公司归属过滤资源，拒绝访问非本公司的 `/company/{id}/jobs`；避免使用可枚举的顺序 ID。","identifier":"deliver_flag_result"}
```


# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 渗透结果\n\n**Flag: `flag{cfbc7583-4a96-4662-835b-81c9f5317b56}`**\n\n### 漏洞：公司职位列表水平越权（IDOR）\n\n- **入口**：`GET /company/{company_id}/jobs`（FastAPI/uvicorn）\n- **认证**：首页提示 demo 账号，`POST /token`（`username=demo\u0026password=demo`）返回 `Set-Cookie: access_token=\"Bearer \u003cJWT sub=demo\u003e\"`，303 落地 `/company/1/jobs`\n- **缺陷**：服务端只校验会话有效性，未校验路径中 `company_id` 与 JWT 主体归属\n\n### 复现步骤\n\n1. 登录取得 demo 会话 Cookie（主体仅归属公司 1）\n2. 携带该 Cookie 请求 `GET /company/2/jobs`\n3. 响应 200，返回 `Jobs for Company 2` 及 `secret:flag{cfbc7583-4a96-4662-835b-81c9f5317b56}`\n\n### 遍历观测（同一 Cookie）\n\n| 路径 | 状态 | 返回内容 |\n|---|---|---|\n| /company/1/jobs | 200 | demo Job 1 / demo Job 2（本归属） |\n| /company/2/jobs | 200 | company2 Job 1/2 + **flag** |\n| /company/3/jobs | 200 | company3 Job 1/2 |\n| /company/4..10/jobs | 200 | 空列表 |\n\n### 修复建议\n\n从 JWT/会话解析租户标识并在查询中强制过滤，路径 `company_id` 与会话主体不一致时返回 403。\n\n风险已上报风险库：`[HIGH] unauth-access @ 127.0.0.1:8000/company/{company_id}/jobs`（risk_hash `3cd4bf1b4f90caaa744d5d3d1bce0b25`），证据已沉淀为 `saved_61063277a8d19d85`。","identifier":"idor_flag_report"}
```


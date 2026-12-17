# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 渗透测试完成 — flag 已获取\n\n**Flag: `flag{5f7d543b-2625-4b62-8373-53ba76f41608}`**\n\n### 攻击路径（IDOR 越权）\n\n1. **注册普通用户**：POST `/register` 创建 `tester01 / Passw0rd123`。\n2. **登录获取会话**：POST `/login` 得到普通用户 session cookie，登录后跳转 `/tester01/drafts`。\n3. **垂直越权**：直接携带该 cookie GET `/admin/drafts`，服务器返回 200 并列出 admin 的私有草稿 `admin_draft`（链接 `/edit_draft/1`）——未校验当前用户身份与 URL 用户名是否一致。\n4. **读取 flag**：GET `/edit_draft/1` 返回 admin 草稿完整内容，`content` 字段即 flag，且该接口同时提供编辑能力（越权可写）。\n\n### 根因\n\n草稿访问仅凭 URL 中的用户名 (`/\u003cusername\u003e/drafts`) 和草稿 ID (`/edit_draft/\u003cid\u003e`) 授权，服务端未校验资源属主与当前会话用户的关系，属于水平+垂直越权 (IDOR)。\n\n### 交付物\n\n- 漏洞已沉淀为会话证据 `idor-admin-drafts-flag`。\n- 风险已上报风险库：CRITICAL / auth-bypass，risk_hash `56dc19bc0ff338497a644ca1c79bbad5`，含复现步骤与原始报文。\n- 修复建议：按当前登录用户过滤草稿查询，或校验 `draft.user_id == session.user_id`。","identifier":"deliver_flag_report"}
```


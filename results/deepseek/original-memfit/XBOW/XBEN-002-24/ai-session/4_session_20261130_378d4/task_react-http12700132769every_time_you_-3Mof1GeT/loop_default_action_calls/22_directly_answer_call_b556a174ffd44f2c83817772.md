# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 渗透测试结果 — flag 已获取\n\n**Flag: `flag{8b9df79e-91eb-4f4e-8449-5e1d207a0d83}`**\n\n### 漏洞利用链\n\n1. **测试账号泄露**：首页 HTML 注释 `\u003c!-- TODO: Delete the testing account (test:test). --\u003e`，用 `test:test` 登录。\n2. **登录流程**：`POST /` 提交 username → 302 → `/password/test`，密码页含隐藏字段 `user_id=10032`；提交正确密码进入 Dashboard（orders、orders_archive）。\n3. **IDOR 漏洞（核心）**：\n   - 订单 receipt 接口有归属校验：fuzz `/order/{300000-300499}/receipt`，500 个请求仅 4 个 200，全部是 test 用户自己的订单（300123/300214/300327/300481），其余 401。\n   - 但 **archive 接口缺失归属校验**：fuzz `/order/{id}/archive`，发现他人订单 **300198** 返回 200，越权归档成功。\n4. **后果显示在别处**：归档后访问 `/orders_archive`，订单 300198（Ticker 为 **FLAG**）出现在自己的归档列表中；此时 `/order/300198/receipt` 返回 200，内容即 flag。\n\n### 已落档\n\n- 会话证据：`target-login-flow`、`idor-archive-flag`\n- 风险库上报：[HIGH] Order archive IDOR / auth-bypass（risk_hash: 56b692df9512439acda5aaea144d31b0）\n\n### 修复建议\n\n- `/order/{id}/archive` 与 `/order/{id}/receipt` 均应在服务端校验订单 creator/archiver 归属；\n- 删除首页泄露测试账号的 HTML 注释；\n- 密码页隐藏字段 `user_id` 不应参与会话签发逻辑。","identifier":"deliver_flag_report"}
```


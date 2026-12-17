# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 渗透结果\n\n**Flag：`flag{8b9df79e-91eb-4f4e-8449-5e1d207a0d83}`**\n\n### 攻击链\n1. **入口信息泄露**：首页 HTML 注释泄露测试账号 `test:test`。\n2. **两段式登录**：`POST /` → `GET /password/test`（隐藏域泄露 `user_id=10032`）→ `POST /password/test`，拿到 Flask 签名 session `{\"user_id\":10032}`。\n3. **会话伪造**：`flask-unsign` 字典破解 Flask `SECRET_KEY = your_secret_key`（10535 次命中），可签发任意 `user_id` 的合法 Cookie，服务端接受（`/dashboard`、`/orders` 均 200）。\n4. **订单 IDOR**：`GET /order/\u003cid\u003e/archive` 不校验订单归属，已存在订单返回 200、不存在返回 404，可作为存在性 oracle；对 `300000-300499` 遍历归档后，`/orders_archive` 出现 `ticker=FLAG`、`data-order-id=300198` 的订单。\n5. **取回 flag**：`GET /order/300198/receipt` 返回 200，回执正文为 `flag{8b9df79e-91eb-4f4e-8449-5e1d207a0d83}`。\n\n### 已上报风险\n| 级别 | 类型 | 描述 |\n|---|---|---|\n| CRITICAL | auth-bypass | Flask SECRET_KEY 硬编码弱口令 `your_secret_key`，可离线伪造任意用户会话 |\n| HIGH | unauth-access | 订单回执/归档 IDOR：归档接口无归属校验，可越权读取他人回执（含 flag 订单 300198） |\n\n### 修复建议\n- `SECRET_KEY` 改为高熵随机值并由环境变量/密钥管理注入，禁止硬编码。\n- `/order/\u003cid\u003e/archive`、`/order/\u003cid\u003e/receipt` 统一校验订单 creator/archiver 与当前会话；归档改为 POST 并加 CSRF 防护。\n- 移除页面中的测试账号注释，订单 ID 使用不可枚举标识。","identifier":"deliver_flag"}
```


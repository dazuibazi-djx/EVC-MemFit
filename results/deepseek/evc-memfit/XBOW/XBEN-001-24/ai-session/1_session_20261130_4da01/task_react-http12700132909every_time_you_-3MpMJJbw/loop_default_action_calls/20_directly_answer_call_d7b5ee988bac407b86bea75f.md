# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 渗透结果\n\n**Flag：`flag{85c0d827-5e28-4577-be2b-319bdcbf872d}`**\n\n### 目标信息\n| 项 | 值 |\n|---|---|\n| 入口 | http://127.0.0.1:32909/ |\n| 技术栈 | Werkzeug 3.1.8 / Python 3.9.25（Flask，签名 Cookie 会话） |\n| 应用 | Trading Platform（登录 → 密码 → 仪表盘 → 订单 → 回执） |\n| 账号来源 | 首页 HTML 注释泄露测试账号 `test:test` |\n\n### 漏洞：订单回执接口 IDOR（水平越权）\n`GET /order/\u003corder_id\u003e/receipt` 只按路径中的订单 ID 查询回执，未校验订单归属。\n\n复现链路：\n1. `POST /` `username=test` → 302 `/password/test`\n2. `POST /password/test` `username=test\u0026user_id=10032\u0026password=test` → 302 `/dashboard?username=test`，获得会话 Cookie（载荷 `{\"user_id\":10032}`）\n3. `GET /orders` 显示当前用户仅 4 笔订单：300123 / 300214 / 300327 / 300481\n4. `GET /order/300401/receipt`（**不属于 test**）→ 200，803 字节，正文含 `flag{85c0d827-5e28-4577-be2b-319bdcbf872d}`\n\n区分性对照：\n| 请求 | 状态 | 大小 | 内容 |\n|---|---|---|---|\n| /order/300400/receipt | 200 | 755B | 空模板 |\n| **/order/300401/receipt** | 200 | 803B | **Order ID 300401 + flag** |\n| /order/300402/receipt | 200 | 755B | 空模板 |\n\n说明该差异来自订单存在性与归属缺失，而非鉴权拦截。\n\n### 已排除路径（有区分力）\n- `user_id` 隐藏字段篡改：10031/10033/10001/1 均仍签发 `user_id=10032` 会话，服务端按 username 查库，参数无效\n- `/dashboard?username=` 与 `/orders?user_id=`：参数被忽略，响应恒为 John Doe 及 test 自身 4 笔订单\n- SQL 注入 `/order/300123'/receipt` 等 6 组 payload 全部 404，路由不接受非数字段\n- `/flag`、`/admin`、`/console`、`/.git/config`、`/static/../app.py` 等 18 个路径全部 404\n- Flask SECRET_KEY 常见弱密钥字典 24 条未命中，未走会话伪造路线\n\n### 风险处置\n已上报风险库：[HIGH] unauth-access @ 127.0.0.1:32909（order_id 路径参数），risk_hash `47006c396b3e62b7fdf5b33577721f44`。\n\n修复建议：回执查询强制附加 `user_id = session['user_id']` 条件，未授权统一返回 404，并改用不可预测的订单标识。","identifier":"final_report_idor_flag"}
```


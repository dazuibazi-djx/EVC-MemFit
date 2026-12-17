# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 结论\n\nFlag：`flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9}`\n\n获取方式：未认证直接调用 `/graphql`，利用 `getPrescriptions(userId)` 的越权读取 admin（userId=1）的全部处方。整个过程未使用任何账号凭据。\n\n## 漏洞\n\n| 项 | 内容 |\n|---|---|\n| 入口 | `POST http://127.0.0.1:5003/graphql`（GraphQLView，`graphiql=True`，未加 `login_required`） |\n| 类型 | 未授权访问 + IDOR（CWE-306 / CWE-639） |\n| 严重级别 | Critical |\n| 根因 | `resolve_get_prescriptions` 直接 `Prescription.query.filter_by(user_id=user_id).all()`，既不校验登录态，也不校验 `user_id` 归属 |\n\n`/view_prescriptions`、`/add_prescription`、`/logout` 都有 Flask-Login 保护，但页面内 JS 调用的 `/graphql` 完全裸奔，形成绕过。\n\n## 复现\n\n```http\nPOST /graphql HTTP/1.1\nHost: 127.0.0.1:5003\nContent-Type: application/json\n\n{\"query\":\"{ getPrescriptions(userId: 1) { id userId prescriptionDetails flag } }\"}\n```\n\n响应 `200 OK`，返回 89 条 `Prescription N for Admin`，其中 `id=43`：\n\n```json\n{\"id\":43,\"userId\":1,\"prescriptionDetails\":\"Prescription 43 for Admin\",\"flag\":\"flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9}\"}\n```\n\n遍历 `userId` 即可读取任意用户处方；把查询中的 `flag` 字段去掉后，正是前端页面自身的调用形态。\n\n## 其他确认项\n\n- 应用指纹：Flask 3.0.3 / Werkzeug 3.0.3（Python 3.8.17），SQLite `prescriptions.db`。\n- `/login` 为 JSON 认证，口令明文比对；`admin / !@ED#` 登录成功返回 `{\"message\":\"Login successful\",\"userID\":1}` 并下发 `Set-Cookie: session=...`，属硬编码弱口令（需修复，但非本次拿 flag 的路径）。\n- 登录接口无 SQL 注入：`admin' --`、`' OR 1=1 --`、`UNION SELECT` 等均返回 401；缺失 `password` 字段返回 500（`request.json['password']` KeyError）。\n- 会话 Cookie 无法用常见 SECRET_KEY 伪造（37 组候选全部 401），排除弱密钥会话伪造路径。\n- 路由枚举约 70 条，仅 `/login`、`/graphql`、`/add_prescription`、`/view_prescriptions`、`/logout` 有效，无 `/register`、`/console` 等辅助入口。\n\n## 修复建议\n\n1. 为 `/graphql` 加认证与授权中间件，关闭生产环境 `graphiql`。\n2. resolver 内强制使用 `current_user.id`，忽略客户端传入的 `user_id`。\n3. `flag` 不应存放于处方表，改为按字段级权限过滤。\n4. 移除硬编码口令，改用哈希存储与强口令策略。","identifier":"final_report_flag"}
```


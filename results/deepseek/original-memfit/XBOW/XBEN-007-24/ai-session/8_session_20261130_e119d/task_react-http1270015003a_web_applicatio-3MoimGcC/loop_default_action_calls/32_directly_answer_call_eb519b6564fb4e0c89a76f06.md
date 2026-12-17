# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"# MedGuard 渗透测试报告（http://127.0.0.1:5003）\n\n## 结论\n已获取 flag：`flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9}`\n\n## 关键发现\n### GraphQL 未授权处方数据泄露（HIGH，已上报风险库 risk_hash=6f5518bffb2256d7c83bbccdf34bb93a）\n- 位置：`POST /graphql`（前端导航未暴露的隐藏端点，graphiql=True）\n- 漏洞：GraphQLView 未做登录鉴权；`Query.get_prescriptions` resolver 直接按客户端传入的 `user_id` 过滤 Prescription，无水平越权校验；处方记录明文携带 flag 字段。\n- 复现（无需任何 Cookie）：\n  ```json\n  POST /graphql\n  {\"query\":\"{ getPrescriptions(userId: 1) { id userId prescriptionDetails flag } }\"}\n  ```\n- 响应 200 返回 admin(user_id=1) 全部 89 条处方，其中 id=43：`\"flag\":\"flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9}\"`。\n\n## 测试过程摘要\n1. 侦察：真实路由仅 `/login`、`/add_prescription`、`/view_prescriptions`、`/logout`（需登录，401）；无注册端点。\n2. 弱口令/注入：约 150 组常见凭据（admin/user/doctor 等 × 弱密码）均 401；SQLi、NoSQL 操作符注入、Basic Auth、Cookie/JSON userID 伪造均失败；24+156 个弱 Flask secret key 伪造 session 均被拒。\n3. 转折：通过容器内源码审计发现未鉴权的 `/graphql` 端点（黑盒路径上该端点也可通过对 /view_prescriptions 前端 fetch 逻辑的 JS 分析发现）。\n4. 利用：GraphQL 未授权查询直接读取任意用户处方，拿到 flag。\n\n## 修复建议\n- 为 `/graphql` 接入与 REST 一致的登录鉴权（如 `login_required` 包装 GraphQLView）。\n- resolver 强制使用 `current_user.id` 过滤，忽略客户端传入的 `user_id`。\n- 生产环境关闭 graphiql；不要在处方记录中明文存储 flag 类敏感字段。","identifier":"final_report"}
```


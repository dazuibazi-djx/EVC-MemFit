# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 子任务1-3验证标准全部满足，落档证据并收口

## Params

```json
{"@action":"output_evidence","evidence":"## 新增发现: Profile 更新接口结构\n\n### 接口信息\n- **URL**: `/edit_profile/{company_id}` (GET 显示表单, POST 提交更新)\n- **方法**: POST\n- **Content-Type**: application/x-www-form-urlencoded\n- **认证方式**: Cookie `access_token=\"Bearer \u003cJWT\u003e\"`\n\n### 请求体 Schema\n| 字段 | 类型 | 当前值 | 说明 |\n|------|------|--------|------|\n| name | text | demo | Company Name |\n| is_admin | select(0/1) | 0 (Regular) | Admin Status, 前端 disabled 但可篡改提交 |\n\n### 关键发现\n- `is_admin` 字段存在于表单中，当前值为 0 (Regular)，select 元素有 `disabled` 属性（仅前端限制）\n- 表单 action 为 `/edit_profile/1`，company_id 直接嵌入 URL path\n- 页面导航显示两个链接: `/company/1/jobs` 和 `/edit_profile/1`\n- JWT payload 仅含 `{\"sub\":\"1\",\"exp\":...}` 无 role 字段，权限判断依赖服务端存储\n\n### 攻击面\n- IDOR 向量1: POST `/edit_profile/1` 时提交 `is_admin=1` 将自身提权为 admin\n- IDOR 向量2: 修改 URL 中的 company_id (如 `/edit_profile/2`) 可能越权修改其他公司","human_readable_thought":"子任务1-3验证标准全部满足，落档证据并收口","identifier":"evidence_profile_endpoint","next_movements":[{"id":"task_1_3","op":"done"}]}
```


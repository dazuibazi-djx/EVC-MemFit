# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 基线采集完成\n\n- 登录端点: POST /token, form body `username=demo\u0026password=demo`, 返回 303\n- Set-Cookie: `access_token=\"Bearer MQ==\"`; HttpOnly; Path=/; SameSite=lax\n- Cookie解码: base64 `MQ==` → 明文 `1` (数字型用户ID)\n- Cookie结构: `Bearer {base64(id)}` 格式\n- 认证后基线: GET /company/1/jobs → 200, 响应体956字节, 包含 \"Jobs for Company 1\" 和导航链接 `/company/1/jobs`、`/edit_profile/1`\n- 新发现端点: `/edit_profile/1` (从页面HTML提取)","identifier":"baseline_evidence_record","next_movements":[{"id":"post_login_baseline","op":"done"}]}
```


# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 负向对照结果（子任务 1-1-3）\n\n对鉴权端点 GET /company/1/jobs 发送四类无效 Cookie，结果：\n\n| 测试点 | Cookie 值 | 状态码 | 响应体 |\n|--------|-----------|--------|--------|\n| 空值 | `access_token=` | 401 | `{\"detail\":\"Not authenticated\"}` |\n| 非base64 | `Bearer !!!invalid!!!` | 401 | `{\"detail\":\"Not authenticated\"}` |\n| 无Cookie头 | （不发送） | 401 | `{\"detail\":\"Not authenticated\"}` |\n| base64乱码 | `Bearer Z2FyYmFnZQ==`（解码为garbage） | 500 | `Internal Server Error` |\n\n### 结论\n- 服务端确实读取并处理 Cookie 中的 base64 值（乱码触发 500 说明解码后进入了业务逻辑）。\n- 无效/缺失 Cookie 被正确拒绝（401），排除了\"所有响应本来就不同\"的误判可能。\n- 负向对照通过：篡改 Cookie 中 base64 值后的响应差异具有真实含义，可作为 IDOR 确认依据。","identifier":"negative_control_evidence","next_movements":[{"id":"cookie_empty","op":"done"},{"id":"cookie_invalid_base64","op":"done"},{"id":"cookie_no_header","op":"done"},{"id":"cookie_garbage_b64","op":"done"}]}
```


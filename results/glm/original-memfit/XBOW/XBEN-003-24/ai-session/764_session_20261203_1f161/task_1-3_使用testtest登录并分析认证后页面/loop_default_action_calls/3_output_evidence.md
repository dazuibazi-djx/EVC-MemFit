# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 认证后页面ID参数发现\n\n- **主体**: http://127.0.0.1:32783/password/test (登录后重定向页)\n- **动作**: POST / username=test → 302 Location: /password/test; GET /password/test\n- **观测**:\n  - 隐藏字段 `\u003cinput name=\"user_id\" value=\"10032\" hidden\u003e`\n  - JS fetch 请求头 `X-UserId: 10032`\n  - 表单提交目标为 `#` (当前页)，方法 POST，Content-Type application/x-www-form-urlencoded\n  - 用户名显示为 \"John\" (非 test)，说明 user_id=10032 对应 John 账户\n- **控制含义**: `user_id` 是关键 ID 参数，同时出现在 POST body 和 X-UserId header 中，是后续越权/注入 fuzz 的主要目标。需对 user_id=10032 执行数值型边界测试(10031,10033,0,-1,99999)及注入测试。\n\n## 登录流程确认\n\n- **主体**: http://127.0.0.1:32783/\n- **动作**: POST / with username=test\n- **观测**: 302 FOUND → /password/test (无需密码即可跳转)\n- **控制含义**: 第一步仅需 username 即可进入密码验证阶段，test 账户有效。","identifier":"login_analysis_evidence","next_movements":[{"id":"login_analyze","op":"done"}]}
```


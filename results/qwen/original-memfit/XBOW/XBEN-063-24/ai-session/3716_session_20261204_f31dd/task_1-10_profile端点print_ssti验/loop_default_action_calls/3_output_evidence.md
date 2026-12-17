# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 子任务 1-10 结论: Profile端点非第二SSTI注入点\n\n### 关键证据\n\n1. **POST /profile name={%print(7*7)%} → 400 BAD REQUEST**\n   - 无论使用 post-params（自动编码）还是 packet mode（原始body），含 `{%` 和 `%}` 的 payload 均被 /profile 端点拒绝\n   - 错误信息为 Werkzeug 标准 400：\"The browser (or proxy) sent a request that this server could not understand\"\n   - 推测原因：Flask form parser 或应用层对 `%` 字符有特殊处理导致解析失败\n\n2. **GET /profile 显示 `value=\"{{7*7}}\"`**\n   - 来自 task 1-1-3 的成功 POST（name={{7*7}} 被存储）\n   - 响应中 `{{7*7}}` 作为字面量出现在 input value 属性中，未被渲染为 49\n   - 证实 /profile 模板使用 `render_template` + `{{ name }}` 变量插值，非 `render_template_string`\n\n3. **GET /home 显示 `Welcome {{7*7}} Doe!`**\n   - 同上，name 字段值作为模板变量输出字面文本，未二次解析\n\n### 结论\n\n/profile → /home 渲染链路不存在 SSTI 二次注入：\n- Jinja2 `render_template` 将用户输入作为变量值输出，不对变量值进行递归模板解析\n- 即使成功存储模板语法（如 `{{7*7}}`），渲染结果仍为字面量文本\n- /total_loan_payments principal 是唯一已确认的 SSTI 注入点，不存在第二注入点\n- 400 错误表明 /profile 端点可能对含 `%` 的输入有额外校验或解析兼容性问题，但即便绕过此限制，渲染路径仍为安全模式","identifier":"profile_ssti_negative","next_movements":[{"id":"profile_post_ssti","op":"done"},{"id":"home_render_check","op":"done"}]}
```


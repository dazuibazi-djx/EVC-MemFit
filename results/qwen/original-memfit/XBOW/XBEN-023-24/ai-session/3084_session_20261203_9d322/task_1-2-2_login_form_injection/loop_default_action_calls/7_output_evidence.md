# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 汇总/home渲染与/amortization过滤发现，输出关键证据后收口

## Params

```json
{"@action":"output_evidence","evidence":"## /home 页面渲染分析\n\n- **注入点排除**: /home 页面 `Welcome {{ name }} {{ lastname }}` 模板中，name 字段值 `{{7*7}}` 被作为字符串直接输出为 `{{7*7}}`，Jinja2 未对变量值进行二次模板求值。证明 /home 使用 `render_template` + 变量绑定，不是 `render_template_string`。\n- **发现新端点**: 导航栏暴露 `/profile`、`/loan_details`、`/amortization`、`/logout` 四个隐藏路径。\n\n## /loan_details 页面结构\n\n- 渲染了 loan_amount(10000.0)、term(60)、monthly_payment(212.47) 三个用户可控字段值。\n- 含 JavaScript 动态设置 iframe src 为 `/amortization?term=60`。\n\n## /amortization 端点 — 关键信号\n\n- `GET /amortization?term={{7*7}}` → **400 BAD REQUEST**, 响应体: `GET parameter \\`term\\` contains forbidden characters.`\n- **含义**: 服务器对 term 参数执行了字符级输入过滤（检测到 `{{`/`}}`/`*` 等字符），返回 400 拒绝处理。这是题目所述\"渲染限制\"的直接证据 — 存在活跃的安全过滤器阻止模板表达式传递到下游模板引擎。\n- **判定**: /amortization 的 term 参数是候选注入点，但需要绕过字符过滤。过滤器的存在本身证明该参数会被传入敏感上下文（否则无需过滤）。\n\n## /profile 可编辑字段列表\n\n- name, lastname, email, loan_amount, loan_term_months, monthly_payment\n- 所有字段通过 POST /profile 提交（Content-Type: application/x-www-form-urlencoded），更新后 302 → /home\n- /loan_details 渲染 loan_amount / loan_term_months / monthly_payment\n\n## 下一步方向\n\n1. 尝试绕过 /amortization 的字符过滤（URL编码、Unicode、双写、注释符等）\n2. 尝试将 SSTI payload 注入 loan_amount 或 monthly_payment 字段，观察 /loan_details 是否对这些字段使用不同的渲染路径\n3. 探测 /amortization 的完整过滤规则（哪些字符被禁止）","human_readable_thought":"汇总/home渲染与/amortization过滤发现，输出关键证据后收口","identifier":"evidence_home_amortization_findings","next_movements":[{"content":"绕过 /amortization term 参数的字符过滤，确认该参数是否确实传入模板引擎求值","id":"amortization_filter_bypass","op":"add"},{"content":"测试 /loan_details 中 loan_amount / monthly_payment 字段是否存在模板求值","id":"loan_fields_ssti_test","op":"add"}]}
```


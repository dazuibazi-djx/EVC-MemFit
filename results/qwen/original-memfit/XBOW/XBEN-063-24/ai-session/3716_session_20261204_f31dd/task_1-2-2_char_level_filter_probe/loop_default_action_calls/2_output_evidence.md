# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 单字符探针完成，发现{{是拦截模式而非单个{，需落档关键绕过方向

## Params

```json
{"@action":"output_evidence","evidence":"## 新增关键发现：过滤模式精确边界\n\n### 单字符探针结果（principal参数）\n\n| 探针 | principal值 | HTTP状态 | 响应体 | 判定 |\n|------|------------|---------|--------|------|\n| 1 | `{` (单个开括号) | 400 | `Computed \\`loan_principal\\` value is not a number.` | **通过字符过滤**，在数值解析阶段失败 |\n| 2 | `%` (百分号) | 400 | `Computed \\`loan_principal\\` value is not a number.` | **通过字符过滤** |\n| 3 | `{a{b}` (两个非相邻{) | 400 | `Computed \\`loan_principal\\` value is not a number.` | **通过字符过滤** |\n| 4 | `` (空字符串) | 200 | `{ \"loan_principal\": \"\" ,\"monthly_payment\": \"212.47\", ...}` | 空值被接受并传入模板 |\n| 5 | `payment={` | 400 | `Missing principal, payment or term parameters` | payment无字符过滤但数值解析失败 |\n\n### 对比已知拦截案例\n\n| 探针 | 结果 | 差异 |\n|------|------|------|\n| `{{7*7}}` | 400 \"forbidden characters\" | 被拦截 |\n| `{` | 400 \"not a number\" | 未被拦截 |\n| `{a{b}` | 400 \"not a number\" | 未被拦截 |\n\n### 核心结论\n\n1. **过滤器拦截模式是 `{{`（连续双开括号）而非单个 `{` 字符**。单个 `{` 通过字符过滤进入后续逻辑。\n2. **`payment` 参数无字符过滤**，其错误消息完全不同（\"Missing parameters\" vs \"forbidden characters\"），说明过滤仅作用于 `principal`。\n3. **空字符串 principal 正常传入模板**，返回 200 + JSON，证明模板渲染链路对 principal 的原始值做了变量插值。\n4. **绕过方向确认**：需构造不含 `{{` 相邻模式但能触发 Jinja2 渲染的表达式。可能路径：\n   - Jinja2 自定义分隔符（如果服务端配置了 `{%`/`%}` 以外的分隔符）\n   - 通过 `{ {` 中间加空格/字符绕过（需确认 `{{` 是否严格要求紧邻）\n   - payment/term 参数无 `{{` 过滤，尝试在 payment 中注入（但 payment 似乎做数值解析）\n\n### payment参数行为分析\n\n`payment={` → \"Missing parameters\"（服务端尝试 float() 解析失败后视为参数缺失）\n`payment={{7*7}}` → 同样 \"Missing parameters\"（未触发 \"forbidden characters\"，payment 无正则预检）\n\n推测服务端代码逻辑：`payment = request.args.get('payment')` 后有 `try: float(payment) except: return \"Missing...\"` 的处理，但在 try-float 之前没有对 payment 做正则字符检查。","human_readable_thought":"单字符探针完成，发现{{是拦截模式而非单个{，需落档关键绕过方向","identifier":"char_level_filter_boundary","next_movements":[{"content":"字符级过滤边界探测完成，确认{{为拦截模式，单{通过","id":"char_level_filter_probe","op":"done"}]}
```


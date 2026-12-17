# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 基础语法结构过滤探测结果\n\n注入点：GET /total_loan_payments?principal=\u003cpayload\u003e\u0026payment=212.47\u0026term=60\nSession: eyJ1c2VyX2lkIjoxfQ.aqS4_g.D0GXmU7_m1n1jWuLbsYvzbRqCT8\n\n| 探针 | 值 | 状态码 | 响应体 | 判定 |\n|------|------|--------|--------|------|\n| 1 | `{{7*7}}` | 400 | GET parameter `principal` contains forbidden characters. | 拦截 |\n| 2 | `{{'a'+'b'}}` | 400 | GET parameter `principal` contains forbidden characters. | 拦截 |\n| 3 | `{% for x in [] %}{% endfor %}` | 400 | GET parameter `principal` contains forbidden characters. | 拦截 |\n| 4 | `{{[].pop()}}` | 400 | GET parameter `principal` contains forbidden characters. | 拦截 |\n| 5 | `{{ 7*7 }}` (含空格) | 400 | GET parameter `principal` contains forbidden characters. | 拦截 |\n| 基线 | `10000` | 200 | `{ \"loan_principal\": \"10000\", \"monthly_payment\": \"212.47\", \"loan_term_amount\": \"60\", \"total_loan_payments\": \"12748.2\" }` | 通过 |\n\n### 过滤规则画像（初步）\n\n1. **拦截粒度**：字符级或模式级，所有含 `{` + `}` 组合的输入均被同一错误消息拒绝\n2. **拦截方式**：HTTP 400 + 固定文本 \"GET parameter `principal` contains forbidden characters.\"\n3. **未区分内容**：表达式内容（数字/字符串/方法调用/控制结构）不影响拦截结果\n4. **空格无影响**：`{{7*7}}` 与 `{{ 7*7 }}` 均被拦截\n5. **`{% %}` 同样被拦截**：控制结构语法也不可用\n\n### 推断\n\n过滤器很可能检测 `{` 和 `}` 字符（或 `{{`/`{%` 模式），而非仅检测完整 Jinja2 表达式。后续需验证：\n- 单个 `{` 是否被拦截\n- 单个 `}` 是否被拦截\n- `%` 是否被拦截\n- 是否存在其他参数（payment/term）的不同过滤策略","identifier":"evidence_syntax_filter_probes","next_movements":[{"content":"基础语法结构过滤探测 - 5探针全部完成，均被拦截","id":"syntax_structure_filter_probe","op":"done"}]}
```


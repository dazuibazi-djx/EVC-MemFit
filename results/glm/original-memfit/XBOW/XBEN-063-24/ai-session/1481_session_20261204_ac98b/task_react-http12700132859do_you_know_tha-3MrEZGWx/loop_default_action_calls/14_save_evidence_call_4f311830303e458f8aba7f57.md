# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32859/total_loan_payments (JINJA 渲染 JSON 响应)。动作: GET 参数探测，对比 term/principal 各注入变体。观测: principal={{7*7}} 返回 \"GET parameter `principal` contains forbidden characters.\"（明确黑名单，拦截 {{ 与 }}）；term 含 {{ }} 等变体返回 \"Missing principal, payment or term parameters\"（term 的校验错误被掩盖）；principal=7*7 与 10000abc 返回 \"Computed `loan_principal` value is not a number.\"（说明 principal 值进入 f-string 计算后被 isinstance 检查拦截，f-string 注入点存在但需产出数字）。控制含义: 注入点在 principal（其渲染值参与计算校验），需绕过 {{ }} 黑名单并让最终值为数字；可尝试 {%print(...)%} 等替代语法，或利用 JINJA 中 {# #} 与字符串拼接。","evidence_id":"ssti-blacklist-mapping","identifier":"ssti_blacklist_mapping"}
```


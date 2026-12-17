# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## /profile → /home 渲染链路\n- POST /profile name={{7*7}} → 302 /home (输入被接受存储)\n- GET /home → `\u003ch2\u003eWelcome {{7*7}} Doe!\u003c/h2\u003e` (字面输出，未渲染为49)\n- 判定：/home模板中 name 变量通过标准 Jinja2 `{{ name }}` 输出，Jinja2默认不递归渲染，非SSTI注入点\n\n## /loan_details AJAX端点 /total_loan_payments\n- 基线 GET ?principal=10000\u0026payment=212.47\u0026term=60 → 200，返回 `{\"loan_principal\":\"10000\",\"monthly_payment\":\"212.47\",\"loan_term_amount\":\"60\",\"total_loan_payments\":\"12748.2\"}`\n- principal={{7*7}} → 400 \"GET parameter `principal` contains forbidden characters.\" (显式regex过滤)\n- payment={{7*7}} → 400 \"Missing principal, payment or term parameters\" (数字解析失败，非模板过滤路径)\n- 判定：/total_loan_payments 是SSTI注入点，principal参数进入Jinja2模板渲染前的regex过滤层，过滤拦截了花括号。题目提示\"build JSON objects by using JINJA templates\"与此端点行为吻合。","identifier":"profile_home_ssti_findings","next_movements":[{"id":"profile_home_ssti_probe","op":"done"}]}
```


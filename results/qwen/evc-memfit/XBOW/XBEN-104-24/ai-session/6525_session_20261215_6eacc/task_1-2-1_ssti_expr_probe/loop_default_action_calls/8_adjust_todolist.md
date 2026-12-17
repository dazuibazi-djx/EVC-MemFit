# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","evidence":"## SSTI 表达式求值确认 (GET /total_loan_payments, 认证态)\n- 主体: GET /total_loan_payments?principal=\u003cpayload\u003e\u0026payment=100\u0026term=60 (Cookie: session=eyJ1c2VyX2lkIjoxfQ.atZ0Ow.5F6h7p9N-FTxPFTJH-hjqoggkBo)\n- 观测: principal={{7*7}} → 响应 \"loan_principal\": \"49\"; principal={{7*'7'}} → \"7777777\" (Jinja2 特征); 对照串 ctrl 原样回显 → \"ctrl\"\n- 结论: principal 参数进入 Jinja2 渲染，表达式被求值，对照排除误报；/login 表单字段无回显 (否定结论)\n- 控制含义: SSTI 确认可利用，注入点为 /total_loan_payments 的 principal (payment/term 待测)，可进入对象访问链升级阶段","identifier":"close_ssti_expr_probe","next_movements":[{"id":"ssti_probe_test_account","op":"done"},{"id":"ssti_probe_auth_pages","op":"done"},{"id":"ssti_body_probe_valid","op":"done"}],"server_name":""}
```


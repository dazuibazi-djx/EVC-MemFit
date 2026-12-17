# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## SSTI 表达式求值确认 (Jinja2)\n- 主体: http://127.0.0.1:32890/total_loan_payments (GET, principal 参数, 需认证 session)\n- 动作: 带 Cookie session=eyJ1c2VyX2lkIjoxfQ.atZ0Ow... 发送 GET /total_loan_payments?principal=\u003cpayload\u003e\u0026payment=100\u0026term=60\n- 观测: principal={{7*7}} → 响应 loan_principal:\"49\"; principal={{7*'7'}} → \"7777777\" (Jinja2 特征); 对照串 ctrl → 原样回显 \"ctrl\"\n- 控制含义: principal 参数未经净化直接进入 Jinja2 模板渲染, SSTI 已确认 (CWE-1336), JSON 响应由 Jinja 模板构造, 与题面提示吻合\n- 登录入口: POST /login, 凭据 test:test (页面注释泄露), 302 → /home, Set-Cookie session=...","identifier":"ssti_expr_confirm_evidence","next_movements":[]}
```


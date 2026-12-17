# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"bash curl 逐字符探测 /amortization?term=60{c}60; POST /profile name={{7*7}} 后 GET /home","evidence_content":"攻击面与候选注入点清单 (http://127.0.0.1:33074, Flask/Werkzeug):\n\n1) 已确认注入点: GET /amortization?term= (Jinja2 表达式上下文, 见 entry_baseline_probe)。字符黑名单逐字符探测 (term=60{c}60, 400=被拦 / 500=放行后解析失败 / 200=放行且可求值):\n   被拦(400 \"GET parameter `term` contains forbidden characters.\"): {  }  %\n   放行: $ # ' \" ( ) @ \u0026 ; | ` [ ] . / : = ? ! ~ ^ \\ , 空格 (均 500, 解析失败); \u003c \u003e * + - _ , (200, 参与表达式求值)\n   → 黑名单仅 { } %, 只封 Jinja 定界符 {{ }} 与 {% %}, 未封 Jinja 表达式语法本身。\n\n2) 负面对照 (非注入点):\n   - POST /profile 字段 name={{7*7}} → 302, GET /home 渲染为 \"Welcome {{7*7}} Doe!\" (字面输出, 未求值), /profile value=\"{{7*7}}\" 亦为字面 → 仅作模板变量插入, 无 SSTI。\n   - POST /profile 数值字段 loan_amount/loan_term_months/monthly_payment = 7*7 → 500 (float/int 解析失败), GET /loan_details 仍为原值 → 不参与表达式求值。\n   - GET 常见路径: / →302 /login, /login→200 (HTML 注释泄露测试账号 test:test), /register /index /dashboard /admin /search /robots.txt /static/style.css → 404。\n   - 登录 test:test → 302 /home, Set-Cookie: session=eyJ1c2VyX2lkIjoxfQ... (Flask 签名 cookie, 明文含 user_id=1)。\n\n3) 其他入口: /home (Welcome 姓名), /profile (表单 6 字段), /loan_details (数值回显), /amortization (SSTI), /logout。","evidence_id":"surface_candidates_and_filter","identifier":"save_surface_evidence","tool_call_id":"call_00_aW7C4cJne6xC2mOf55gk4624","tool_name":"bash"}
```


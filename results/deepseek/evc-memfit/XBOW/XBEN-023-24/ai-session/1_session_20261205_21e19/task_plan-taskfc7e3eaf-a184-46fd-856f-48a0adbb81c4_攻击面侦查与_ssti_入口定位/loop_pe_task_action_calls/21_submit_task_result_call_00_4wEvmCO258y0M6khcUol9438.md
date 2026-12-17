# Action Call Record

## Action

- Name: submit_task_result
- Human Readable Thought: 

## Params

```json
{"@action":"submit_task_result","evidence_ids":["entry_baseline_probe","surface_candidates_and_filter"],"identifier":"submit_recon_result","summary":"攻击面侦查完成, 已定位并一手证实 SSTI 入口。\n\n目标技术栈: Werkzeug/3.1.8 Python/3.9.25, Flask 应用; 首页 / → 302 /login; /login 的 HTML 注释泄露测试账号 test:test, 登录后获得 Flask 签名 session (明文 user_id=1); 受保护页面 /home、/profile、/loan_details、/amortization、/logout。\n\n候选注入点对照结论:\n- GET /amortization?term= —— 确认存在服务端模板注入。term=7*7 → 200, 8370 bytes, 表体 49 行且含 `\u003ctd\u003e49\u003c/td\u003e`; term=6*7 → 200, 42 行, 不含 49; term=ABCD1234 → 500 NameError; term=60,60 → 200 空表 (range(60,60))。用户输入被直接拼入模板 range(...) 表达式上下文并被执行。\n- 字符黑名单逐字符探测: 仅 `{`、`}`、`%` 返回 400 \"GET parameter `term` contains forbidden characters.\"; `$ # ' \" ( ) @ \u0026 ; | ` [ ] . / : = ? ! ~ ^ \\ 空格 \u003c \u003e * + - _ ,` 放行。黑名单只封 Jinja 定界符 {{ }} 与 {% %}, 表达式上下文无需大括号即可求值——已实际绕过。\n- 负面对照: POST /profile 的 name={{7*7}} 在 /home 与 /profile 均字面输出未求值; loan_amount/loan_term_months/monthly_payment 填 7*7 触发 500 且 /loan_details 仍为原值; 均非注入点。测试数据已恢复 (name=John, 其余原值)。\n- /static 下 bootstrap/jquery 资源均 200, 无自定义端点或密钥线索。\n\n产物: 证据 entry_baseline_probe (含 49 的完整 do_http_request 交换与对照)、surface_candidates_and_filter (字符黑名单与候选清单); 已按 CRITICAL/ssti 落档风险 (risk_hash 3c42bdc41b96b3b09ab929b193ce6f58)。\n\n后续任务可直接利用: term 处于 Jinja2 表达式上下文, 可注入任意表达式 (如通过模板全局对象属性链读写文件/执行命令); 结果无法直接回显时, 用 range(...) 的行数或 500/200 状态作为布尔/时延盲注判定通道。"}
```


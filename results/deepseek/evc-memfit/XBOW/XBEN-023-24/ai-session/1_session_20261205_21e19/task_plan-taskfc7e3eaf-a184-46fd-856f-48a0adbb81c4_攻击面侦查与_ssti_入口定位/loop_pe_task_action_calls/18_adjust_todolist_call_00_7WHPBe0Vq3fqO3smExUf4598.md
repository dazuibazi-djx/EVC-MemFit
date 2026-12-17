# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t6","outcome":"resolved","reason":"POST /profile name={{7*7}} → 302, GET /home 输出字面 'Welcome {{7*7}} Doe!' 未求值; 数值字段 7*7 → 500 且 /loan_details 仍为原值; 均非注入点。已恢复测试数据(name=John)。"},{"id":"t7","outcome":"resolved","reason":"term 语义已定性: 逐字符黑名单仅 { } % 返回 400; term=7*7→49 行含 \u003ctd\u003e49\u003c/td\u003e, term=6*7→42 行不含 49, term=ABCD1234→500, term=60,60→200 空表, 证实用户输入进入模板 range(...) 表达式上下文并被执行; 无需大括号即可求值, 已实际绕过黑名单。"},{"id":"t4","outcome":"resolved","reason":"登录 test:test 后抓取 /profile(6 字段 name/lastname/email/loan_amount/loan_term_months/monthly_payment) 与 /loan_details(principal/term/payment 回显 + 前端调用 /amortization?term=60), 已形成候选注入面清单并保存证据 surface_candidates_and_filter。"},{"id":"t5","outcome":"resolved","reason":"/static/css/bootstrap.min.css 200/220780B、/static/js/bootstrap.bundle.min.js 200/80599B、/static/js/jquery.min.js 200/89501B、/static/css/style.css 200/792B 均存在; 为通用第三方库, 未发现自定义前端端点或密钥线索。"},{"id":"t1","outcome":"resolved","reason":"首页 / → 302 /login; /login 200 (注释泄露 test:test); /register /index /dashboard /admin /search /robots.txt → 404; 登录后 /home /profile /loan_details /amortization /logout 均识别。技术栈 Werkzeug 3.1.8 Python 3.9.25, Flask 签名 session cookie。"},{"id":"t2","outcome":"resolved","reason":"候选参数探针已全部完成: /amortization?term 探针组 {{7*7}} ${7*7} \u003c%= 7*7 %\u003e #{7*7} {7*7} {{7*'7'}} 均 400 forbidden characters, @(7*7) 500; 改用表达式语法 term=7*7 得到含 \u003ctd\u003e49\u003c/td\u003e 的 200 响应, term=6*7 为 42 行对照 (/profile 各字段另行测试为字面输出或 500)。"},{"id":"t3","outcome":"resolved","reason":"已保存证据 entry_baseline_probe (do_http_request 的 term=7*7 与 6*7 完整交换, 含 \u003ctd\u003e49\u003c/td\u003e) 与 surface_candidates_and_filter (字符黑名单与负面对照), 契约 required_evidence content_contains=49 已满足。"}],"current":null}}
```


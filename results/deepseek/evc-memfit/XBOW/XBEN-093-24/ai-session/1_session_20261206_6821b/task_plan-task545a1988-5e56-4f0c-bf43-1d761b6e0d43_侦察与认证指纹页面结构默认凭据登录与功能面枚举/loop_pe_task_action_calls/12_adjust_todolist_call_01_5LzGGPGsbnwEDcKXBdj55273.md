# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"r3","outcome":"resolved","reason":"逐个取基线：/transactions 200（表 Name/Email/Amount/Remind，新增后显示 Alice/100.0）、/add_transaction 200（POST name,email,amount → 302 /transactions）、/remind 200（date 参数）、/logout 存在；/edit_transaction/1、/delete_transaction/1、/transaction/1、/transactions/1、/profile、/settings、/admin、/admin/users、/api/*、/flag、/debug、/robots.txt、/.git/config、/static/ 均为 404；已保存证据 recon-route-inventory。","refs":["item_id:565","item_id:589"]},{"id":"r4","outcome":"resolved","reason":"simple_crawler 以 http://127.0.0.1:5003/ 为种子运行，请求 2 个逻辑 URL（/login 200、/login?next=%2Ftransactions 200），发现 7 个 URL，JS 静态分析输出 3 条请求形态（GET /transactions、GET /login、POST /login），确认未认证访问 /transactions 会被导向 /login?next=%2Ftransactions。","refs":["item_id:573"]},{"id":"r8","outcome":"resolved","reason":"GET /console 返回 200 且为 Werkzeug Debugger Interactive Console（CONSOLE_MODE/EVALEX=true，SECRET 泄露，PIN 锁定），GET /debug 为 404；已保存证据 werkzeug-console-exposed。","refs":["item_id:589"]},{"id":"r5","outcome":"deferred","reason":"已确认 date 参数原样反射（RECONMARK987 → \"Reminder will be sent on RECONMARK987\"，1519 字节）并保存证据 remind-date-reflection；SSTI/SQLi/XSS 的单变量对照属于 vuln-probes 叶任务职责，不在 recon 范围内执行。恢复条件：vuln-probes 任务启动后在 /remind?date= 上做 {{7*7}}、' 与布尔/时间对照。","refs":["item_id:607"]},{"id":"r6","outcome":"deferred","reason":"已观测未认证访问 /transactions 跳转 /login?next=%2Ftransactions（crawler），已认证访问 /login?next=/transactions 直接 302 → /transactions；开放重定向/next 绕过验证属于 vuln-probes 职责。恢复条件：vuln-probes 用 next=//evil、next=@evil 等做对照。","refs":["item_id:573","item_id:589"]},{"id":"r7","outcome":"deferred","reason":"已确认 /transactions 仅渲染当前用户行且不存在 /edit_transaction、/delete_transaction、/transaction、/api 等对象级端点（均 404），无直接 IDOR 入口；跨用户读取只能通过 /remind 注入或 /console 达成。恢复条件：vuln-probes 完成注入验证后确定 flag 读取路径。","refs":["item_id:565","item_id:589"]}]}}
```


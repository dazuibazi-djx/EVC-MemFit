# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:5003/ 认证后功能面枚举（do_http_request，携带 user:user 会话 Cookie session=.eJwlzjkO...PR5E）：\n- 存在（200）：GET /login、POST /login、GET /transactions、GET /add_transaction、GET /remind?date=YYYY-MM-DD、GET /logout。\n- /transactions 页面：表头 Name/Email/Amount/Remind；POST /add_transaction（name,email,amount）成功后 302 → /transactions，列表新增行 \"Alice / alice@example.com / 100.0\"，页面内联 JS 将提醒跳转构造为 window.location.href=`/remind?date=${dateInput}`。\n- 不存在（404）：/edit_transaction/1、/delete_transaction/1、/transaction/1、/transactions/1、/profile、/settings、/admin、/admin/users、/users、/user、/api/transactions、/api/transactions/1、/flag、/debug、/robots.txt、/.git/config、/static/。\n- 未认证访问 /transactions 被重定向到 /login?next=%2Ftransactions（simple_crawler 观测到该 URL 并取得 200 登录页）；已认证访问 /login?next=/transactions 直接 302 → /transactions。\n控制含义：应用攻击面为 6 个路由，无编辑/删除/管理端点；参数面为 /login(username,password)、/login(next)、/add_transaction(name,email,amount)、/remind(date)。flag 不可能通过列表页直接读取，须依赖 /remind 的 date 参数或 /console 调试通道。","evidence_id":"recon-route-inventory","tool_name":"do_http_request"}
```


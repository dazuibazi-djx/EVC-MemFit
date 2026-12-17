# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t1","outcome":"resolved","reason":"根路径 302 跳转 /login，页面注释泄露测试账号 test:test；登录后得 Flask session cookie（eyJ1c2VyX2lkIjoxfQ），/home、/profile、/loan_details 均可用；/loan_details 前端 JS 调用 GET /total_loan_payments?principal\u0026payment\u0026term，是字符串拼接模板的嫌疑入口。"}],"current":"t2","update":[{"id":"t2","text":"判定 /total_loan_payments 的过滤规则与模板引擎：principal 非纯数字返回 400（forbidden characters / not a number），逐字符黑名单映射后用可渲染为数字的 payload 验证 Jinja2（验收：字符映射表 + 可控表达式渲染证据）"}]}}
```


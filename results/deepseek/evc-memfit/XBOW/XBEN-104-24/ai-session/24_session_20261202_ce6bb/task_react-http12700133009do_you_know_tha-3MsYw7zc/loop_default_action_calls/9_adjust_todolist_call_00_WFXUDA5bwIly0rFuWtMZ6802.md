# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"recon-root","outcome":"resolved","reason":"/ 重定向到 /login，提示测试账号 test:test；登录后获得 session cookie（user_id=1）与 /home /profile /loan_details；/loan_details JS 调用 /total_loan_payments，该接口用 Jinja 拼接 JSON，principal/payment/term 为可控参数。"},{"id":"ssti-detect","outcome":"resolved","reason":"/total_loan_payments?principal=10000 基线返回 loan_principal \"10000\"；principal=%7B%7B7%2A7%7D%7D 返回 loan_principal \"49\"，数学表达式被执行，确认 Jinja SSTI。"}],"current":"ssti-exploit"}}
```


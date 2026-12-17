# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"todo_add_crawl_items","todo_delta":{"add":[{"id":"pwd_test_test","text":"目标：POST /password/test username=test\u0026user_id=10032\u0026password=test 完成登录，记录跳转与会话；来源：/password/test 表单；验收：拿到登录后主页与凭据。"},{"id":"idor_user_id","text":"待探索：user_id=10032 为客户端可控隐藏字段，后续 fuzz 相似值（归 vuln_test 任务）。"}],"close":[{"id":"login_test","outcome":"resolved","reason":"POST / username=test 返回 302 Location: /password/test，GET /password/test 返回 200，含隐藏字段 username=test、user_id=10032、显示 Welcome, John!。无 Cookie，流程为两步登录。","refs":["call_57c6ccbf59ce629a39aa3bc2","call_06bdafba2c0ca6f99ccf9deb"]}],"current":"pwd_test_test"}}
```


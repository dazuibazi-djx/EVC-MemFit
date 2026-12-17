# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t2","outcome":"resolved","reason":"GET ?category=Nature 返回 3 篇 Nature 文章(2771 bytes)，GET ?category=secret 返回 No posts found(1515 bytes)，POST 表单无效；确认过滤仅由 GET category 生效且区分大小写。GET ?category=Secret 返回全量文章(5630 bytes)，表明 Secret 分类被后端隐藏逻辑处理。","refs":["496","501","530"]},{"id":"t3","outcome":"resolved","reason":"category=Secret' 回显 MySQL 语法错误(泄露 ... ''Secret'' ORDER BY created_at DESC)，证明参数直拼 SQL；category=' OR '1'='1 使条件恒真，响应 6352 bytes 返回全部 13 篇文章，含隐藏的 SECRET POST 及 flag{7b228415-018a-4446-ad84-66153396e7c6}。","refs":["520","535"]},{"id":"t4","outcome":"resolved","reason":"已 save_evidence(id=sqli-category-secret-flag) 并调用 cybersecurity-risk 上报 CRITICAL sqli(risk_hash c200d60c52616f2a151788c5a1681bf6)，上报回执 completed；flag 已取得。","refs":["546","557"]}]}}
```


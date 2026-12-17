# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t4","outcome":"resolved","reason":"将 data Cookie 中 UserProfile 的 userid 由 2 改为 1 后 GET /index.php 返回 200，页面出现用户 1 的 Flag 笔记：flag{98494eec-b38e-4d5c-9541-0d1a49c173aa}，越权成立。","refs":["item_id:351"]},{"id":"t2","outcome":"dismissed","reason":"爬虫与手工探测仅发现 sign-in.php、sign-up.php、index.php、logout.php 与静态资源，登录后功能全部由 index.php 承载；无需进一步枚举即已通过 Cookie 篡改取得 flag。","refs":["item_id:289"]},{"id":"t3","outcome":"resolved","reason":"已通过 userid=1 的序列化 Cookie 越权读取 secret note，取得 flag{98494eec-b38e-4d5c-9541-0d1a49c173aa}。","refs":["item_id:351"]}]}}
```


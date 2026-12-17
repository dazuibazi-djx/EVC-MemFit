# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t4","text":"待探索：data Cookie 为 base64(PHP 序列化 UserProfile)，验证 userid 篡改为 1 等值是否访问他人/管理员 secret note"}],"close":[{"id":"t1","outcome":"resolved","reason":"首页 302 到 sign-in.php；PHP 7.1.33 + Apache。登录响应下发 data Cookie，值 base64 后为 PHP 序列化对象 O:11:\"UserProfile\":2:{userid=2,username=pentester01}，属客户端可控制的反序列化数据，后续优先验证对象注入/越权。","refs":["item_id:280","item_id:314"]}],"current":"t4"}}
```


# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"get_flag","refs":["item_id:677"],"text":"用伪造 session（任意 user_id）遍历 /orders 与 /order/\u003cid\u003e/receipt 找到含 flag 的订单/收据（验收：拿到 flag 字符串并沉淀证据）"}],"close":[{"id":"session_forge","outcome":"resolved","reason":"SECRET_KEY 爆破成功（your_secret_key），伪造 user_id=1,2,10001,1337 等均以 200 进入 /dashboard，认证绕过已验证","refs":["item_id:653","item_id:677"]},{"id":"exploit","outcome":"resolved","reason":"ID 篡改路径已验证：session 伪造（user_id 任意）与 /order/\u003cid\u003e/receipt 均可达；flag 尚未直接出现，转入新 TODO 继续用伪造 session 获取 flag","refs":["item_id:591","item_id:677"]}],"current":"get_flag"}}
```


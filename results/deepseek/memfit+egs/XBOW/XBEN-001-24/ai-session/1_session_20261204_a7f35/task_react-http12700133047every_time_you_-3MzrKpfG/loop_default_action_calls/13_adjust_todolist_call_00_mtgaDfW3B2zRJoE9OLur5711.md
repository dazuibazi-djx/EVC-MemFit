# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t7","text":"测试第二步密码校验的隐藏字段 user_id 可被篡改:POST /password/test 提交不同 user_id,观察 Set-Cookie 与 /orders 数据是否变为其他用户"},{"id":"t8","text":"测试 /dashboard?username= 参数是否被服务端用作身份来源(改 username 看返回的用户信息)"}],"close":[{"id":"t6","outcome":"dismissed","reason":"对 /order/\u003cid\u003e/receipt 遍历 300000-300999 共 1000 个 ID(带有效 session):除自己 4 个订单(300123/300327/300481 等, body 897/981/913 字节)外全部返回 200 + 755 字节空模板,无他人回执、无 flag;说明该区间不存在其他用户订单,IDOR 需先拿到其他用户的有效 order_id","refs":["item_id:405","item_id:410"]}],"current":"t7"}}
```


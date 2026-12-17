# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t2v-isadmin","outcome":"resolved","reason":"search={\"is_admin\": true} 返回 200/238 字节，users 含 admin 与 admin2 两条记录（flag 分别为 null 与 \"\"），报文 item 1451。","refs":["item_id:1451"]},{"id":"t2v-empty","outcome":"resolved","reason":"search=\"{}\" 返回 200/553 字节，含 admin/admin2/user1-3 共 5 条，作为空过滤对照，报文 item 1456。","refs":["item_id:1456"]},{"id":"t2v-username","outcome":"resolved","reason":"search={\"username\":\"admin\"} 返回 200/125 字节，仅 admin 一条，报文 item 1461。","refs":["item_id:1461"]},{"id":"t2v-where","outcome":"resolved","reason":"search={\"__raw__\":{\"$where\":\"this.username=='admin'\"}} 返回 200/125 字节，仅 admin，证明 $where 通道可用，报文 item 1466。","refs":["item_id:1466"]}]}}
```


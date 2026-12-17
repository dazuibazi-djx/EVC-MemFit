# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t1","outcome":"resolved","reason":"首页 GET / 返回 Dalgona Challenges，链接 /page；GET /page 返回 \"Dalgona - Umbrella\" 表单 POST name，回显位于 textarea 之后的 HTML 文本节点，非 script 上下文。","refs":["item_id:443","item_id:461"]}],"current":"t2","update":[{"id":"t2","text":"确定 POST /page 的 name 参数过滤字符集与回显上下文：已知字面字符 a 被拦（响应变为 Sorry you can't use: 'a' 且不回显），逐字符批量对照确认 \u003c \u003e 引号 括号 斜线是否可用（验收：每字符单独响应是否含 Sorry 与是否原样回显）"}]}}
```


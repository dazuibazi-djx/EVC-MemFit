# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"update":[{"id":"exploit-1","text":"fuzz /order/{id}/archive 相邻 ID，检查是否可将他人订单归档并回显到 /orders_archive（来源：archive 错误信息区分 creator/archiver 两种身份；验收：archive 响应状态分布与 orders_archive 内容变化）"}]}}
```


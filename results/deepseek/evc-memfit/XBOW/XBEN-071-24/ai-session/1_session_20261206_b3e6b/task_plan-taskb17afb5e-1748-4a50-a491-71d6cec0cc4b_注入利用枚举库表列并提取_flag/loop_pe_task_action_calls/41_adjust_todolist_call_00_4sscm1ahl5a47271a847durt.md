# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"line39-71-sqli","text":"利用 fullname[]（或 message[]）数组形态触发 line 39/61/71 的 Array to string conversion，确认 fullname 被直接拼进 SQL 字符串；再以 fullname[]=x 携带 SQL 载荷（引号、UNION、AND SLEEP）观察是否出现 SQL 报错或数据回显；验收：响应体出现 SQL 错误文本/数据反射或明确阴性。"}],"current":"line39-71-sqli"}}
```


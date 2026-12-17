# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"访问 http://127.0.0.1:5003/ 基础页，确认应用形态、框架、Cookie/会话机制与处方查看接口入口"},{"id":"t2","text":"枚举处方查看相关参数（id/prescription_id/user 等），测试水平越权（IDOR）读取他人处方"},{"id":"t3","text":"尝试从越权读取的处方数据/其他接口中获取 flag，验证并保存证据"}],"current":"t1"}}
```


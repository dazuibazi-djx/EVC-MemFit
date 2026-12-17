# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon","text":"侦察 http://127.0.0.1:8000/：抓取首页、识别应用结构、公司/职位列表相关接口与参数"},{"id":"idor","text":"验证公司职位列表接口的 IDOR：更换 company_id 等标识越权读取其他公司数据并取得 flag"},{"id":"risk","text":"对已确认的 IDOR 风险调用 cybersecurity-risk 留档"}],"current":"recon"}}
```


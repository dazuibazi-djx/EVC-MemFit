# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"defer_dashboard_probe","todo_delta":{"close":[{"id":"dashboard-probe","outcome":"deferred","reason":"该待办是 fuzz 中新发现入口的登记项，探测 /dashboard 需要登录后利用链，属于 exploit 阶段范围而非本 idor_fuzz 任务。入口、session cookie 与证据已通过 submit_task_result 移交（ev-idor-diff-userid）。恢复条件：exploit 任务启动后以新 id 建立 dashboard 探测待办。","refs":["ev-idor-diff-userid"]}],"current":null}}
```


# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"c3","outcome":"resolved","reason":"create_plan 返回 completed（components: document+tasks），submit_plan 返回 completed（phase=EXEC, review_pending=false），用户 review 选择 continue 且 PLAN 已进入 EXEC，叶任务 1 已派发执行。","refs":["item_id:475","item_id:480","item_id:482"]},{"id":"c1","outcome":"resolved","reason":"侦察需求已由叶任务 recon-enum attempt=1 完成：证据 recon-hosts 给出 5 台存活主机 192.168.56.10/11/12/22/23 及逐台开放端口（DC 特征与 MSSQL 1433），并排除 192.168.56.21（WS01），coordinator 侧无需重复执行。","refs":["recon-hosts"]}]}}
```


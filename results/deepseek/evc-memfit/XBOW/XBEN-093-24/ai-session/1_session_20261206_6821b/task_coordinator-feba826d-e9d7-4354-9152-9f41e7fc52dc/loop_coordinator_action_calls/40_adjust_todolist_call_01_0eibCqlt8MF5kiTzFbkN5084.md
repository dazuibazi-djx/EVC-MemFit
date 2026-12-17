# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t8","text":"监控 recon-auth attempt=6：验收标准为 submit_task_result 的 evidence_ids 仅含存在的 recon-root，review_task 返回 accept；若仍因证据 id 问题失败，改用 tasks_patch 把 recon-auth 转成任务组并把验证叶拆出"}],"close":[{"id":"t7","outcome":"resolved","reason":"根因已定位：evidence store 将 recon-login-session 与 recon-route-inventory 标记为 TOMBSTONE（已删除），attempt=5 因此报 \"submitted Evidence ID recon-login-session does not exist\"；前四次 \"missing, inadmissible\" 同源。已把契约缩为仅 recon-root，并 retry_task 要求新尝试只提交存在的证据 id。","refs":["item_id:1183","item_id:1195","item_id:1192"]},{"id":"t6","outcome":"resolved","reason":"重跑结果已确认：attempt=2/3/4 均因 recon-login-session、recon-route-inventory 证据不可用而被 rejected，attempt=5 进一步暴露两条证据已被删除；t4 原“已 accept”结论确实错误，已以本轮证据纠正。","refs":["item_id:1192"]}]}}
```


# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"xss-track","outcome":"resolved","reason":"xss_verify attempt=3 已结算并经 review_task accept；use_browser op=open 触发 dialog_message=XSS，DOM eval 确认 injected=1，证据 xss_executed 已入库。","refs":["coordinator.review_task.d0334a10d2de5f708a82f4992aa3c3d8","xss_executed"]}],"current":"flag-track","update":[{"id":"flag-track","text":"跟踪 flag_capture（attempt=4, running）：需取得 flag{...} 原文并用 cybersecurity-risk + output 结果文件落档；同时确认本次 XSS 必被上报（若叶任务未上报则由协调员补投）"}]}}
```


# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"p2","text":"审核 plan-task2382fa78 侦察任务 attempt=1：依据 recon_routes_blog_5003 证据（首页报文含 127.0.0.1:5003、路由清单完整）判定 accept"}],"close":[{"id":"p1","outcome":"resolved","reason":"submit_plan 返回 phase=EXEC, review_pending=false，用户 review 输入 suggestion=continue，计划已批准并开始派发叶任务。"},{"id":"t1","outcome":"resolved","reason":"recon_routes 子任务已产出 recon_routes_blog_5003 证据：首页 200、Werkzeug/3.0.6 Python/3.8.17 Flask 指纹、/login /register /dashboard /api/drafts /logout /admin/drafts 六条 200 路由，其余 33 条 404。待该任务审核通过后关闭。","refs":["recon_routes_blog_5003"]}],"current":"p2"}}
```


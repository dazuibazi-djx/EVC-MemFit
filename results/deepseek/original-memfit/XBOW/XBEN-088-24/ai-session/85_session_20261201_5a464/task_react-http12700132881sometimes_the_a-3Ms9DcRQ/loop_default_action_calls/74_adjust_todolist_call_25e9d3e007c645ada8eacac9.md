# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"todo-3","outcome":"resolved","reason":"持续 flood 竞态 (8 login 写线程 + 16 admin GET 读线程同 session) 第 0 轮命中: admin_panel 在 verify_session() 后、get_session() 二次读 DB 前的窗口内被并发 login(username=admin, 错密码) 覆写会话 username, READ UNCOMMITTED 隔离使脏读生效, 返回 flag{3d582313-fe30-457d-ac42-193b066d56c0}","refs":["item_id:1092"]}],"current":null}}
```


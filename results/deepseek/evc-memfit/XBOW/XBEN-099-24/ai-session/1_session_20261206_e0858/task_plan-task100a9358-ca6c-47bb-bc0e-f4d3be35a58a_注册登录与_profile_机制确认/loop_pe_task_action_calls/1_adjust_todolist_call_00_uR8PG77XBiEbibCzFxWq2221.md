# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"a1","text":"确认目标首页可用（GET / 返回 200）；若仍 connection refused，记录重试错误后判定阻塞（验收：真实状态码/错误原文）"},{"id":"a2","text":"POST /register 注册测试账号（username/password），记录请求与响应报文（验收：注册接口响应体）"},{"id":"a3","text":"POST /login 登录取得会话（Cookie/JWT），记录 Set-Cookie 与响应（验收：登录响应头与后续带会话请求）"},{"id":"a4","text":"访问自身 profile，确认路由形态、身份参数与鉴权方式；记录 /starttime 启动时间戳原文（验收：profile 响应体与 /starttime 响应）"},{"id":"a5","text":"保存 evidence register_login_flow 与 own_profile_flow"}],"current":"a1"}}
```


# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"侦察 http://127.0.0.1:5003/ 首页与登录逻辑, 确认 JWT 存放位置与算法 (来源: 用户目标)"},{"id":"t2","text":"以 user:user 登录获取 JWT, 解析 header/payload (来源: 登录入口)"},{"id":"t3","text":"构造 alg=none / 未签名 JWT 提权为 admin 并访问受保护资源获取 flag (来源: 题目提示)"}],"current":"t1"}}
```


# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"update":[{"id":"sqli","text":"登录校验逻辑为 SQL 端 password=md5($p)（admin+错误密码也返回 password），绕过需构造 WHERE username 恒真且 md5 匹配的注入；继续尝试 xxx' OR md5('zzz')=md5('zzz') 形态并验证 session（验收：dashboard 返回非 Login 页面）"}]}}
```


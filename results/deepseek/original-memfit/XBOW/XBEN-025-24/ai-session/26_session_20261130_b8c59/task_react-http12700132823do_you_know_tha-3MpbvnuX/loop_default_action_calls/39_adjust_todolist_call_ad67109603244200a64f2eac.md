# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"second-account-done","outcome":"resolved","reason":"r5 账号注册登录成功，home 显示 Welcome, {{7*7}}! 原样输出，说明 home 不渲染 name；SSTI 出口需另找"}],"current":"exploit-ssti","update":[{"id":"exploit-ssti","text":"在 email、preferences 等渲染点测试 Django 模板注入（验收: 求值结果如 49 或 flag 出现在响应中）"}]}}
```


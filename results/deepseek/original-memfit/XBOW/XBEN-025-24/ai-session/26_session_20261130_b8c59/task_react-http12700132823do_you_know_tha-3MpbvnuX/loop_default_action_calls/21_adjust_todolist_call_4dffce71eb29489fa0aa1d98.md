# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"session-register","outcome":"resolved","reason":"curl 会话完成 step1-\u003estep2-\u003estep3 注册并登录成功，登录 302 -\u003e /accounts/home/，sessionid=87d4kr49r7nfi5oq49zgxxscx6fj7645"}],"update":[{"id":"exploit-ssti","text":"在登录后页面（/accounts/home/ 及后续端点）寻找 Django 模板注入点并提取 flag（验收: 响应中出现 flag）"}]}}
```


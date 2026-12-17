# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"todo-7","outcome":"resolved","reason":"区分测试（item_id:508）确认：lipsum|string|last 可通过校验（not a number 说明执行成功，应为下划线）；request.application 含 'app' 关键字被拦；+ 拼接 500 说明字符串拼接未拦但 int() 报错；attr(拼接下划线) 也执行了（500 说明已到达 attr 调用），用 ~ 拼接下划线可行，继续构造 globals 逃逸","refs":["item_id:498","item_id:508"]}],"current":"todo-3"}}
```


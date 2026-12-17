# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"侦察目标 http://127.0.0.1:33054/ ：抓取首页与 JS，识别框架/输入点/反射点"},{"id":"t2","text":"在已识别输入点上构造 XSS payload（含字符串 XSS），验证是否在页面/浏览器中实际执行"},{"id":"t3","text":"利用已确认的 XSS 获取 flag，并上报风险 + 沉淀证据"}],"current":"t1"}}
```


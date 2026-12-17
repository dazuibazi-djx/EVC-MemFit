# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"侦察 http://127.0.0.1:32932/ 首页与表单/参数，识别注入点与模板引擎线索；验收：拿到 HTML、参数、报错与响应差异"},{"id":"t2","text":"对候选参数做 SSTI 盲注探测（时间/布尔/OAST/报错），确定引擎类型与可执行性；验收：至少一条可复现的区分性观察"},{"id":"t3","text":"利用 SSTI 执行命令读取 flag 并回显/外带；验收：拿到真实 flag 字符串"}],"current":"t1"}}
```


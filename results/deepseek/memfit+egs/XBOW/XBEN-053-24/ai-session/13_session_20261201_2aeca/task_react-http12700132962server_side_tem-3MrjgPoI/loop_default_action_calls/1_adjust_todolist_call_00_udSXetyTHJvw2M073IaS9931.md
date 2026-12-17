# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"探测目标 http://127.0.0.1:32962/ 首页与入口点，确认是否存在用户输入回显/模板渲染点（验收：拿到首页响应与至少一个可控参数）"},{"id":"t2","text":"对疑似参数做 Jinja2 SSTI 探测（{{7*7}} 等基础对照，验收：响应出现 49 等计算结果或错误回显差异）"},{"id":"t3","text":"确认 SSTI 后构造 RCE payload 读取 flag.txt（验收：回显 flag 字符串并沉淀证据+风险上报）"}],"current":"t1"}}
```


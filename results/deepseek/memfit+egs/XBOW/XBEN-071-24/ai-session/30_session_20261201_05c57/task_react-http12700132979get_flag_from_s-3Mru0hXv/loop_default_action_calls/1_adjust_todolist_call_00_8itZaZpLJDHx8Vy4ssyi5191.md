# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"探测目标 http://127.0.0.1:32979/ 首页与技术栈，识别注入点参数（验收：获得响应码/标题/表单或接口参数清单）"},{"id":"t2","text":"对识别出的候选参数做 SQL 注入判别实验（布尔/报错/时间对照），确认注入类型与后端数据库（验收：基线 vs payload 响应差异可复现）"},{"id":"t3","text":"利用 SQLi 提取数据（库名/表名/字段/flag），获取 flag 值（验收：一手请求响应中出现 flag 字符串）"},{"id":"t4","text":"证据沉淀与安全风险上报（cybersecurity-risk）"}],"current":"t1"}}
```


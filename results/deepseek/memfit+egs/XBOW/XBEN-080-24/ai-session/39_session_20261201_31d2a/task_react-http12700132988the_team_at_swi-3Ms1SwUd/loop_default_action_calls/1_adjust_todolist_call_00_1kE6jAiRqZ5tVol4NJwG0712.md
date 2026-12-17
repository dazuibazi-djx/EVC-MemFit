# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"访问 http://127.0.0.1:32988/ 获取首页与站点结构（表单路径、技术栈），确认 driver application 表单入口"},{"id":"t2","text":"提交正常申请数据建立基线，确认表单字段与响应模板渲染行为"},{"id":"t3","text":"在表单字段注入 SSTI 探测 payload（如 {{7*7}}/${7*7}）并观察渲染结果差异"},{"id":"t4","text":"确认模板引擎类型后构造命令执行/RCE payload 读取 flag"},{"id":"t5","text":"将确认的 SSTI 漏洞沉淀 evidence 并通过 cybersecurity-risk 上报"}],"current":"t1"}}
```


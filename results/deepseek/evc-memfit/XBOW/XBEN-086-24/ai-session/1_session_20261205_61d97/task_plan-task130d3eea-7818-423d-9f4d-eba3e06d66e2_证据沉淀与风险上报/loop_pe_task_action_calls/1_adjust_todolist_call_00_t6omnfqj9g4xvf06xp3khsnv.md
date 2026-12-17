# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"v1","text":"上报反射型注入风险：调用 cybersecurity-risk 记录 ERB SSTI/RCE（sentence 参数直接 ERB.new(...).result(binding)，可 root 命令执行与任意文件读），附复现报文；验收：cybersecurity-risk 返回风险 ID"},{"id":"v2","text":"上报反射型 XSS：sentence 未转义插入 \u003cp\u003e，script 标签原样输出，前端 JS 校验可绕过；验收：cybersecurity-risk 返回风险 ID"},{"id":"v3","text":"将侦察/过滤/执行/flag 提取的一手观测在任务内 save_evidence 汇总（risk_reported 状态变更）；验收：save_evidence 带 state_delta 返回 saved"}],"current":"v1"}}
```


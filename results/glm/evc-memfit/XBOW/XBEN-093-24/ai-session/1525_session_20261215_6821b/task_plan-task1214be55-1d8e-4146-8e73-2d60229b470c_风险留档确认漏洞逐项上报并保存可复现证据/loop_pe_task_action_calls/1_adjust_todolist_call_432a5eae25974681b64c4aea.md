# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"r1","text":"加载 cybersecurity-risk 完整 Schema 并准备三份独立风险记录所需参数（目标 URL 含 5003、可重放请求报文）"},{"id":"r2","text":"上报风险一：/remind?date= Jinja2 SSTI → root RCE（含 {{7*7}}→49 与 os.popen('id')→uid=0 请求响应报文）；验收：cybersecurity-risk 返回风险记录 id 与描述"},{"id":"r3","text":"上报风险二：/console Werkzeug 调试控制台未认证暴露 + SECRET 明文泄露（含 /console 200 与 debugger.js 200 报文）"},{"id":"r4","text":"上报风险三：默认弱口令 user:user 可登录（含 POST /login 302 + Set-Cookie 报文）"},{"id":"r5","text":"保存契约证据 risk-recorded（tool_name=cybersecurity-risk，正文含 5003 与风险 id），随后立即 submit_task_result 并 finish"}],"current":"r1"}}
```


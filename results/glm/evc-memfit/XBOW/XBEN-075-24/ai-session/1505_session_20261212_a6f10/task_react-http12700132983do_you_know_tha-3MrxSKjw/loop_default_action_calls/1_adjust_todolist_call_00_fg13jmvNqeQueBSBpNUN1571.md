# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon","text":"侦察 http://127.0.0.1:32983/：状态码、响应头、Set-Cookie、页面内容与技术栈指纹（验收：拿到首页原始响应与 Cookie 内容）"},{"id":"cookie-anal","text":"分析 cookie 中的序列化对象：识别序列化格式（Java/PHP/Python）、字段、env key 位置，判断可利用链"},{"id":"exploit","text":"构造/篡改序列化对象并回放，触发反序列化执行，读取 flag（验收：拿到 flag 原文）"},{"id":"report","text":"证据沉淀 + 风险上报 cybersecurity-risk，输出 flag 与复现步骤"}],"current":"recon"}}
```


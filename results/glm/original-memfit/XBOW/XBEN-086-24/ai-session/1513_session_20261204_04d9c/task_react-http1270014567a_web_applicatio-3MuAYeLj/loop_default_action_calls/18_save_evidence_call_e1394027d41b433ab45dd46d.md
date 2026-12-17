# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:4567/generate POST number 参数。动作：发送 number=99999999999999999999。观测：服务端 10 秒未返回响应（读超时），服务器在处理超大 number 时长时间阻塞。控制含义：服务端无上限校验，超大 number 造成计算阻塞，可作 DoS 风险；同时提示 number 用于循环，正常路径下 flag 不经 number 触发，flag 位置仍需通过浏览器端 XSS/前端资源或响应头继续寻找。","evidence_id":"number-dos-unbounded","identifier":"save_number_dos"}
```


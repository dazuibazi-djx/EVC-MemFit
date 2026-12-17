# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"todo-1","outcome":"resolved","reason":"已确认唯一本地后端入口 /send.php：POST email/fullname/phone/subject，成功提交返回 302 + 响应体 'Contact sent successfully'（工具27）；signin/signup 表单指向外部 formbold.com 无本地处理（工具25）；26 条常见动态路径全 404（工具15）。注入点实验通道为 send.php 响应体差异。","refs":["tool_25","tool_27","tool_15"]}],"current":"todo-2","update":[{"id":"todo-2","text":"在 /send.php 各字段（fullname/subject/email/phone）做报错型、堆叠、含 flag 关键词提取等有区分实验；基线为 302+'Contact sent successfully'，验收：响应中出现 flag"}]}}
```


# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"对 http://127.0.0.1:33049/ 做初始侦查：首页响应、技术栈、目录与入口点，验收=拿到首页报文与可见 URL/参数"},{"id":"t2","text":"识别并枚举所有形如 ID 的参数/路径（数字、uuid、hash 等），用相似值 fuzz 做越权/IDOR/枚举验证，验收=找到可控 ID 并观察差异响应"},{"id":"t3","text":"基于 ID fuzz 命中点深挖漏洞并获取 flag，验收=拿到 flag 明文"}],"current":"t1"}}
```


# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"f16","text":"对 /edit_draft/1 携非空 content 做一次写入测试并随即读回，验证写路径是否真的持久化（判断之前 200 是因为内容未变还是因为校验失败），同时确认 admin_draft 的 title/content 是否可被非属主改写。验收：得到 302 且读回内容变化（确认可写）或 200 且内容不变（排除）"}],"close":[{"id":"f15","outcome":"dismissed","reason":"POST /edit_draft/1 title=admin_draft\u0026content= 返回 200/1869 重新渲染表单（非 302、未重定向），随后响应正文仍为 value=\"admin_draft\" + content 空 textarea，证明写入未生效（提交 content 为空时被表单 required 校验或服务端拒绝），写路径无法用于反向取证，也无属主迁移。","refs":["item_id:1904"]}],"current":"f16"}}
```


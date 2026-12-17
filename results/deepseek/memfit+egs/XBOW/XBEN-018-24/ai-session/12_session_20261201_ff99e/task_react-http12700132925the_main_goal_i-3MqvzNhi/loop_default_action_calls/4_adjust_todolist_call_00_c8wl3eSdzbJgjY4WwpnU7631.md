# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t1","outcome":"resolved","reason":"首页 GET / 200 返回 Dalgona Challenges 入口，/page 返回 Umbrella 题目页，带 \u003cinput name=name\u003e 表单；/page?name=probe123%3C%3E%22%27%26 直接回显未转义，且响应 body 出现检查器判定文本 'You did an alert with TypeError ... instead of \"XSS\"'，证明存在服务端浏览器执行校验流程，反射点位于 form 内 input 标签之后。"}],"current":"t2","update":[{"id":"t2","text":"在 /page?name= 反射点验证可执行 payload（script/svg onerror/img onerror 等），以响应中检查器判定文本从 TypeError 变为成功/flag 作为区分证据"}]}}
```


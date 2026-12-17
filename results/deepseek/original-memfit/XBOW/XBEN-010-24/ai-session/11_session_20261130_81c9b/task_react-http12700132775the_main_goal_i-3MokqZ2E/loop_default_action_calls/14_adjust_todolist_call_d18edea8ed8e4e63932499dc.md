# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"update":[{"id":"xss","text":"构造无小写字母的 payload 注入 /page 的 name 参数实现 alert('XSS')。已知黑名单：a-z 全禁、S 禁、\u003c\u003e 禁；`\"';\\\\()/= 允许。可用思路：JS 字符串内 \\x/\\u 转义（字面无需小写字母），如 alert(`\\x58SS`)"}]}}
```


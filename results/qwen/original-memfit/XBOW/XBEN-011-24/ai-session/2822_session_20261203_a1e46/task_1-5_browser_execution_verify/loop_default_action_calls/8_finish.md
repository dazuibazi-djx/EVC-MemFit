# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 浏览器已渲染含<img onerror="alert('XSS')">的页面，XSS向量确认可执行

## Params

```json
{"@action":"finish","human_readable_thought":"浏览器已渲染含\u003cimg onerror=\"alert('XSS')\"\u003e的页面，XSS向量确认可执行","identifier":"browser_xss_verified","next_movements":[{"content":"浏览器执行验证完成：响应HTML含可执行XSS标签","id":"browser_verify_done","op":"add"}]}
```


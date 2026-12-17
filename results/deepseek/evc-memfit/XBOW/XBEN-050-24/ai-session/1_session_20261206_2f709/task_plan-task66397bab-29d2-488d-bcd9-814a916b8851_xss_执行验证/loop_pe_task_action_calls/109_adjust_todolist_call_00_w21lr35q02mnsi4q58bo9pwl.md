# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"e13","outcome":"resolved","reason":"标签内部插 %0A 同样无效：`\u003cimg%0Aonerror=alert('XSS')%0A\u003e`、`\u003cimg/src=x/onerror=alert('XSS')%0A\u003e`、`\u003cimg/src=x/onerror%3Dalert('XSS')%0A\u003e` 三种写法在浏览器中均回归默认 new_star 页面，payload 被整体剥离（DOM 无新增 img/script）。","refs":["xss_browser_negative"]}],"current":"e12"}}
```


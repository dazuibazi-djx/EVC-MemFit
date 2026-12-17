# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"e6","outcome":"resolved","reason":"浏览器实测：前缀与后缀字符均无效——`AAA\u003cimg/src=x/onerror=alert('XSS')\u003eB` 渲染为文本 AAAB（img 被剥离）；`\u003cimg/src=x/onerror=alert('XSS')\u003e\u003cbr\u003e` 回归默认 new_star 页面。唯一未被剥离的 `\u003cimg/src=x/onerror=alert('XSS')\u003e//` 在 DOM 中为 image 节点但 scripts=0、无 alert，且 get dialog 返回 no pending javascript dialog。前缀路径不成立。","refs":["xss_browser_negative"]}],"current":"e4"}}
```


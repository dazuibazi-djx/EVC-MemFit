# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"r1","text":"侦察：请求 http://127.0.0.1:4567/ 首页原始响应，记录状态码/响应头/正文/框架指纹/参数名与回显位置；验收：0do_http_request 返回完整报文，正文含 127.0.0.1:4567","text_note":""},{"id":"r2","text":"基线回显：对回显参数发送纯字母串，记录其原始字符是否被 HTML 转义，作为后续对照基线；验收：响应片段与发送値逐字符比对"},{"id":"r3","text":"枚举站点可见路径与 JS 文件（index/static/js/robots.txt/常见敏感路径），记录非 404 路径；验收：响应码与内容摘要记录"}],"current":"r1"}}
```


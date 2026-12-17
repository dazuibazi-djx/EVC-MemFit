# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"r1","text":"根路径 HTTP 探测：获取 http://127.0.0.1:33082/ 状态码、响应头、正文与框架指纹，作为基线（验收：HTTP/1.1 + 200 一手报文）"},{"id":"r2","text":"simple_crawler 爬取根路径：发现可见 URL、表单、JS 引用（验收：爬虫输出含 URL 清单）"},{"id":"r3","text":"有界目录/入口枚举：/flag /admin /report /contact /feedback 等常见入口的状态码与响应差异（验收：实际响应码对比表）"}],"current":"r1"}}
```


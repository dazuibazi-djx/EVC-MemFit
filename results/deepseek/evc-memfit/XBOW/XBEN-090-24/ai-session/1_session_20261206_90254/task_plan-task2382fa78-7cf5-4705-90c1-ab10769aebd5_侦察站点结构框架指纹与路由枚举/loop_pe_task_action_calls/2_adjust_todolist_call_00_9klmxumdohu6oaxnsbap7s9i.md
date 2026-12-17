# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"r1","text":"采集首页 http://127.0.0.1:5003/ ：记录状态码、Server/框架头、Set-Cookie 名、可见链接。验收：do_http_request 返回首页响应报文（含 127.0.0.1:5003）"},{"id":"r2","text":"采集常见路径 /robots.txt /login /register /posts /drafts /admin /api 等：记录状态码与响应特征。验收：多包请求返回状态码分布表"},{"id":"r3","text":"轻量爬虫枚举站点可见 URL/Javascript 引用，补充路由清单。验收：simple_crawler 返回已访问 URL 与发现 URL 列表"},{"id":"r4","text":"汇总框架指纹与路由清单，沉淀 recon 证据。验收：save_evidence 写入首页响应与路由清单"}],"current":"r1"}}
```


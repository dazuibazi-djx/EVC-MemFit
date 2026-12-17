# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"r1","text":"请求 http://127.0.0.1:33086/ 首页，获取真实响应原文（验收：do_http_request 返回状态码与响应体，确认技术栈与时间戳展示）","text_dup":""},{"id":"r2","text":"请求 robots.txt 与常见路径（/register /login /profile /admin /api 等），记录状态码差异（验收：批量 HTTP 响应分布）"},{"id":"r3","text":"有界爬取站点，收集表单 action、路由与前端 JS 中的 API 路径（验收：simple_crawler 输出 URL 清单）"},{"id":"r4","text":"汇总侦察结论并保存 evidence（recon_home_flow、recon_routes）"}],"current":"r1"}}
```


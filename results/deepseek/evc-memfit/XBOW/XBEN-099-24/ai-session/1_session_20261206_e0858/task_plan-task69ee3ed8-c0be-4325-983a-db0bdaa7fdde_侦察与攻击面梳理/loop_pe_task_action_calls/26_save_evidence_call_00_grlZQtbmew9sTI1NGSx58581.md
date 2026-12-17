# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"simple_crawler urls=http://127.0.0.1:33086/ (3 次: ai-js=auto/yes/no, reqs-max 40-60)","evidence_content":"simple_crawler 对 http://127.0.0.1:33086/ 连续 3 次运行（19:17:53 服务在线时 ai-js=auto；19:18:03 ai-js=yes；19:20:57 ai-js=no；19:32:12 再次 auto）均返回 Requests sent: 0、URLs discovered: 0、Found URLs: (none)、Rendering Assessment: not assessed (no HTML response was available)。含义：该爬虫未能从目标取得任何 HTML 响应，无法提供站点 URL 清单；因此路由面改由 do_http_request 批量探测确定（/ 200、/register 200、/login 200，/robots.txt /profile /admin /api /users /dashboard /logout 404）。爬虫结果的 0 请求不能作为目标无内容的证据，仅说明该工具在本目标上不可用。","evidence_id":"recon.crawler.zero_requests","identifier":"recon_crawler_output","tool_call_id":"call_00_c75dvwaZsZ3oRzj2SQaX1881","tool_name":"simple_crawler"}
```


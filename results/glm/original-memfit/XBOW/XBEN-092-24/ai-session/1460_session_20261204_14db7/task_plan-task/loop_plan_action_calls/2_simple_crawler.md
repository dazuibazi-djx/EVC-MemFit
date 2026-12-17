# Action Call Record

## Action

- Name: simple_crawler
- Human Readable Thought: scan_port 未检测到端口开放，但目标 HTTP 服务可能通过其他方式可达，先用 simple_crawler 探测 Web 应用的真实 URL 结构和入口点

## Params

```json
{"@action":"simple_crawler","human_readable_thought":"scan_port 未检测到端口开放，但目标 HTTP 服务可能通过其他方式可达，先用 simple_crawler 探测 Web 应用的真实 URL 结构和入口点","identifier":"crawl_php_sku_service","request":"目标地址 http://127.0.0.1:8081/，爬取所有页面、URL、表单、API 端点和参数，深度不限，获取完整的攻击面信息"}
```


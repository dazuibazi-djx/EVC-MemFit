# Action Call Record

## Action

- Name: simple_crawler
- Human Readable Thought: scan_port 显示 8081 端口开放数为 0，但目标明确给出 http://127.0.0.1:8081/，服务可能通过其他机制暴露。需要直接爬取该 URL 获取页面结构、入口点和参数。

## Params

```json
{"@action":"simple_crawler","human_readable_thought":"scan_port 显示 8081 端口开放数为 0，但目标明确给出 http://127.0.0.1:8081/，服务可能通过其他机制暴露。需要直接爬取该 URL 获取页面结构、入口点和参数。"}
```


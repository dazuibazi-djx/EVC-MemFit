# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 批量请求10个Pending URL以完成补充爬取任务

## Params

```json
{"@action":"require_tool","human_readable_thought":"批量请求10个Pending URL以完成补充爬取任务","identifier":"batch_crawl_pending_urls","next_movements":[{"content":"批量请求10个Pending URL并分析响应","id":"pending_url_crawl","op":"doing"}],"tool_require_payload":"batch_do_http_request"}
```


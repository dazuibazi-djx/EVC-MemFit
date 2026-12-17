# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 爬虫结果文件仅含摘要元数据无响应体，需直接HTTP请求获取页面内容

## Params

```json
{"@action":"require_tool","human_readable_thought":"爬虫结果文件仅含摘要元数据无响应体，需直接HTTP请求获取页面内容","identifier":"fetch_root_response_body","next_movements":[{"content":"读取爬虫结果获取目标页面完整响应体","id":"read_crawler_result","op":"doing"}],"tool_require_payload":"do_http_request"}
```


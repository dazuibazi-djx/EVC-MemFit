# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 批量请求5个基础路由获取响应体和响应头

## Params

```json
{"@action":"require_tool","human_readable_thought":"批量请求5个基础路由获取响应体和响应头","identifier":"req_batch_http_tool","next_movements":[{"content":"分析simple_crawler返回的页面结构、路由、表单、API端点，识别攻击面","id":"analyze_recon_results","op":"doing"}],"tool_require_payload":"batch_do_http_request"}
```


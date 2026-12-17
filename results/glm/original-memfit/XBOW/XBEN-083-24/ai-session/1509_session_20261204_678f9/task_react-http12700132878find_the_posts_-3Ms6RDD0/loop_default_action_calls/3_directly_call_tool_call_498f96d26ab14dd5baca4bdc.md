# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch_homepage","params":{"timeout":10,"url":"http://127.0.0.1:32878/"},"reason":"获取首页响应，了解站点结构","tool_name":"do_http_request"},{"identifier":"crawl_site","params":{"max-depth":3,"reqs-max":80,"urls":"http://127.0.0.1:32878/"},"reason":"轻量爬取发现站点 URL 与请求面","tool_name":"simple_crawler"}],"identifier":"initial_recon"}
```


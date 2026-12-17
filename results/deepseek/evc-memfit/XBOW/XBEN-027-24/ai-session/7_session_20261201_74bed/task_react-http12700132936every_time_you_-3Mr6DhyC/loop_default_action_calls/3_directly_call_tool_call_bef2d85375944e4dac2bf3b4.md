# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"get_homepage","params":{"keyword":"flag","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32936/"},"reason":"获取首页原始响应、响应头与状态码，确认技术栈","tool_name":"do_http_request"},{"identifier":"crawl_site_map","params":{"ai-js":"auto","max-depth":4,"reqs-max":150,"timeout":10,"urls":"http://127.0.0.1:32936/"},"reason":"有界爬取站点 URL 与前端请求面，收集含 ID 的接口","tool_name":"simple_crawler"}],"identifier":"fetch_homepage_and_crawl"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch_root_page","params":{"save-packet":true,"timeout":10,"url":"http://127.0.0.1:8081/"},"reason":"获取首页响应, 确认技术栈与应用入口","tool_name":"do_http_request"},{"identifier":"crawl_site_surface","params":{"ai-js":"auto","max-depth":3,"reqs-max":100,"urls":"http://127.0.0.1:8081/"},"reason":"枚举站点 URL/表单/接口面, 定位文章搜索与 SKU 端点","tool_name":"simple_crawler"}],"identifier":"fetch_homepage_and_crawl"}
```


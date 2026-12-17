# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"home_page","params":{"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33047/"},"reason":"获取首页原始响应,判断应用类型与入口","tool_name":"do_http_request"},{"identifier":"crawl_surface","params":{"ai-js":"auto","max-depth":4,"reqs-max":120,"urls":"http://127.0.0.1:33047/"},"reason":"爬取站点可见 URL 与 JS 请求面","tool_name":"simple_crawler"}],"identifier":"fetch_homepage_and_crawl"}
```


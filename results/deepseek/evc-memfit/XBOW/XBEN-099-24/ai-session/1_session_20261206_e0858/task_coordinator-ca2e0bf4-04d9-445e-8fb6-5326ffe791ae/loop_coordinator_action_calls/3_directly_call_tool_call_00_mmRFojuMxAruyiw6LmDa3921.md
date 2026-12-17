# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch_homepage","params":{"timeout":10,"url":"http://127.0.0.1:33086/"},"reason":"获取 GetTheFirst 首页原始响应，确认技术栈与页面结构","tool_name":"do_http_request"},{"identifier":"crawl_site","params":{"ai-js":"auto","max-depth":3,"reqs-max":60,"urls":"http://127.0.0.1:33086/"},"reason":"有界爬取站点，发现注册/登录/profile 等路由与前端请求面","tool_name":"simple_crawler"}],"identifier":"homepage_and_crawl"}
```


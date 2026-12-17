# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"get_homepage","params":{"method":"GET","redirect-times":3,"save-packet":true,"timeout":15,"url":"http://127.0.0.1:8081/"},"reason":"获取目标首页一手响应与响应头，识别技术栈","tool_name":"do_http_request"},{"identifier":"crawl_site","params":{"ai-js":"yes","max-depth":3,"reqs-max":120,"timeout":10,"urls":"http://127.0.0.1:8081/"},"reason":"爬取站点链接与 JS 中的请求面，发现 SKU/article/search 端点","tool_name":"simple_crawler"}],"identifier":"fetch_homepage_and_crawl"}
```


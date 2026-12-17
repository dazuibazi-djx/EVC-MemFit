# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch_page","params":{"keyword":"XSS","timeout":10,"url":"http://127.0.0.1:32956/page"},"reason":"获取 /page 页面内容，寻找反射输入点","tool_name":"do_http_request"},{"identifier":"crawl_site","params":{"ai-js":"no","max-depth":3,"reqs-max":60,"urls":"http://127.0.0.1:32956/"},"reason":"枚举站点可见 URL 与参数","tool_name":"simple_crawler"}],"identifier":"probe_page_and_crawl"}
```


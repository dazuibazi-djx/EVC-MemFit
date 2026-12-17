# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"home_page","params":{"timeout":10,"url":"http://127.0.0.1:32969/"},"reason":"获取博客首页原始响应与入口链接","tool_name":"do_http_request"},{"identifier":"crawl_site","params":{"max-depth":3,"reqs-max":60,"timeout":10,"urls":"http://127.0.0.1:32969/"},"reason":"有界爬取站点，发现包含文件的页面与参数","tool_name":"simple_crawler"}],"identifier":"recon_home_and_crawl"}
```


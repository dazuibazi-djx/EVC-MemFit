# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch_homepage","params":{"method":"GET","timeout":10,"url":"http://127.0.0.1:32937/"},"reason":"获取首页原始响应，识别 LFI 入口参数","tool_name":"do_http_request"},{"identifier":"crawl_site","params":{"ai-js":"no","max-depth":3,"reqs-max":60,"urls":"http://127.0.0.1:32937/"},"reason":"有界爬取站点，发现参数化入口与目录结构","tool_name":"simple_crawler"}],"identifier":"fetch_home_and_crawl"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch_target_home","params":{"timeout":10,"url":"http://127.0.0.1:33052/"},"reason":"抓取目标首页，识别应用与技术栈","tool_name":"do_http_request"},{"identifier":"crawl_target_surface","params":{"max-depth":3,"reqs-max":80,"timeout":10,"urls":"http://127.0.0.1:33052/"},"reason":"有界爬取站点入口与前端请求面","tool_name":"simple_crawler"}],"identifier":"recon_home_and_crawl"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"get_index","params":{"method":"GET","save-packet":true,"timeout":10,"url":"http://127.0.0.1:33051/"},"reason":"获取站点首页响应，判断框架与入口","tool_name":"do_http_request"},{"identifier":"crawl_site","params":{"ai-js":"auto","max-depth":3,"reqs-max":60,"timeout":10,"urls":"http://127.0.0.1:33051/"},"reason":"有界爬取站点，发现登录、资料更新、职位等端点","tool_name":"simple_crawler"}],"identifier":"fetch_home"}
```


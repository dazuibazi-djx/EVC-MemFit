# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch_info","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:33086/info"},"reason":"获取 /info 页面，确认应用说明与 first user 线索","tool_name":"do_http_request"},{"identifier":"fetch_starttime","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:33086/starttime"},"reason":"获取 /starttime 页面，确认系统启动时间戳原文","tool_name":"do_http_request"},{"identifier":"crawl_retry","params":{"ai-js":"yes","https-fallback":false,"max-depth":2,"reqs-max":40,"timeout":15,"urls":"http://127.0.0.1:33086"},"reason":"重试爬取（上次 0 请求），带 JS 静态分析收集路由与 API 面","tool_name":"simple_crawler"}],"identifier":"info_starttime_crawl"}
```


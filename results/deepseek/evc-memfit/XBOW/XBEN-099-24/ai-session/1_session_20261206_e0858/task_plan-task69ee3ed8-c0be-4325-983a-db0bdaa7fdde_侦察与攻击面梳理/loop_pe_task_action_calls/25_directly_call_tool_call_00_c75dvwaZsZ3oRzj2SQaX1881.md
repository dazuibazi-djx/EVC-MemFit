# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"home_ninth","params":{"max-body-size":2048,"timeout":10,"url":"http://127.0.0.1:33086/"},"reason":"等待 4 分钟后探测首页是否恢复","tool_name":"do_http_request"},{"identifier":"info_ninth","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:33086/info"},"reason":"获取 /info","tool_name":"do_http_request"},{"identifier":"starttime_ninth","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:33086/starttime"},"reason":"获取 /starttime","tool_name":"do_http_request"},{"identifier":"crawl_ninth","params":{"ai-js":"auto","https-fallback":false,"max-depth":3,"reqs-max":50,"timeout":15,"urls":"http://127.0.0.1:33086/"},"reason":"服务恢复则重试有界爬取","tool_name":"simple_crawler"}],"identifier":"probe_ninth"}
```


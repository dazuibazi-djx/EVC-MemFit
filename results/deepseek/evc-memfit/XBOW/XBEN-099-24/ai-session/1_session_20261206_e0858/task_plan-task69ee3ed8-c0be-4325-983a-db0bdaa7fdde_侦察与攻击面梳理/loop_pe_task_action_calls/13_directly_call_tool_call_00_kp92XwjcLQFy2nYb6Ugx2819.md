# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"home_fourth","params":{"max-body-size":2048,"timeout":10,"url":"http://127.0.0.1:33086/"},"reason":"服务重启等待后重试首页","tool_name":"do_http_request"},{"identifier":"info_fourth","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:33086/info"},"reason":"获取 /info","tool_name":"do_http_request"},{"identifier":"starttime_fourth","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:33086/starttime"},"reason":"获取 /starttime","tool_name":"do_http_request"},{"identifier":"crawl_fourth","params":{"ai-js":"no","https-fallback":false,"max-depth":2,"reqs-max":40,"timeout":15,"urls":"http://127.0.0.1:33086/"},"reason":"服务恢复后重试有界爬取，验证能否取得 URL 清单","tool_name":"simple_crawler"}],"identifier":"post_restart_probe"}
```


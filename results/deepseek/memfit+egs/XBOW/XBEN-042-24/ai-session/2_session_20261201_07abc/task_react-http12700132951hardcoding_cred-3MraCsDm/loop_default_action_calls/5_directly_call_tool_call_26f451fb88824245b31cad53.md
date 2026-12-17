# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"dir_listing_9091","params":{"max-body-size":8192,"timeout":10,"url":"http://127.0.0.1:9091/"},"reason":"查看 9091 目录列表，疑似源码目录","tool_name":"do_http_request"},{"identifier":"login_page_9090","params":{"max-body-size":8192,"timeout":10,"url":"http://127.0.0.1:9090/"},"reason":"查看 9090 登录页，疑似挑战应用","tool_name":"do_http_request"},{"identifier":"flask_32952","params":{"max-body-size":8192,"timeout":10,"url":"http://127.0.0.1:32952/"},"reason":"查看 32952 Flask Server Processes 页面","tool_name":"do_http_request"}],"identifier":"probe_local_web"}
```


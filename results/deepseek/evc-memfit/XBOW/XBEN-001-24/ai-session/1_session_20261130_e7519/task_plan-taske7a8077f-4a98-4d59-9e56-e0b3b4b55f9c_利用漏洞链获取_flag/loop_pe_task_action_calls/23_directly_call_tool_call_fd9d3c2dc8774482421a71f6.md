# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"检查 32904 静态目录下是否有自定义 JS 或隐藏文件","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"exclude-code":"404","fuzztag":true,"max-body-size":800,"max-requests":10,"url":"http://127.0.0.1:32904{{params(path)}}","variables":{"path":["/static/js/","/static/js/app.js","/static/js/main.js","/static/js/custom.js","/static/js/script.js","/static/js/receipt.js","/static/js/orders.js","/static/css/","/static/img/","/static/"]}},"identifier":"static_files_check"}
```


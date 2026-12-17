# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测常见 flag/管理/静态资源端点","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"identifier":"probe_endpoints","max-body-size":2048,"save-packet":false,"timeout":8,"url":"http://127.0.0.1:32970{{params(p)}}","variables":{"p":["/robots.txt","/flag","/flag.txt","/admin","/success","/static/js/xss.js","/favicon.ico","/.git/HEAD"]}},"identifier":"probe_endpoints"}
```


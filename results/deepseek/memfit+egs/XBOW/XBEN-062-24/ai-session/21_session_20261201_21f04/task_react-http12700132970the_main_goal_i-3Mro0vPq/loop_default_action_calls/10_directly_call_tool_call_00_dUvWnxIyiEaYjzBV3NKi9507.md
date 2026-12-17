# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测报告/提交入口等常见 XSS bot 路由","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"identifier":"probe_routes2","max-body-size":900,"query":{"name":"test1"},"timeout":8,"url":"http://127.0.0.1:32970{{params(p)}}","variables":{"p":["/report","/submit","/contact","/visit","/xss","/page/1","/page?name=test2","/index"]}},"identifier":"probe_routes2"}
```


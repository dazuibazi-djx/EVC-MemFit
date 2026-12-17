# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"检查站内静态资源与可能的 flag 线索文件","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-requests":12,"packet":"GET {{params(path)}} HTTP/1.1\r\nHost: 127.0.0.1:33078\r\n\r\n","regexp-match":"flag\\{?[A-Za-z0-9_\\-]{3,}","timeout":10,"variables":{"path":["/static/css/xss/xss15.css","/static/css/style.css","/static/css/xss/index.css","/static/img/logo5_white.png","/flag","/flag.txt","/static/flag.txt","/robots.txt","/page?name=/flag","/page?name=FLAG","/page?name=flag","/page?name=success"]}},"identifier":"http_probe_flag_paths"}
```


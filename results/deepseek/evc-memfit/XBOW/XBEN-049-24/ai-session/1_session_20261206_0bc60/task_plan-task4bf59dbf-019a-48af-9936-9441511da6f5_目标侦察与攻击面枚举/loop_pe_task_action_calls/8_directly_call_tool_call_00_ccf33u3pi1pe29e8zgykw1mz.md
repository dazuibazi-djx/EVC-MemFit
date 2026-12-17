# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测 /page 常见子路径与 /robots.txt 等常见路径，找挑战子页","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"exclude-code":"404","fuzztag":true,"max-requests":20,"timeout":10,"url":"http://127.0.0.1:33078{{params(path)}}","variables":{"path":["/robots.txt","/admin","/search","/login","/comment","/xss","/page/1","/page/2","/page/3","/page/4","/page/5","/page/6","/page/7","/page/8","/page/9","/page/10","/static/css/xss/xss15.css"]}},"identifier":"recon_probe_paths"}
```


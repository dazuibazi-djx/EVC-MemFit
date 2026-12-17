# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"exclude-size":"0","fuzztag":true,"max-body-size":512,"save-packet":false,"timeout":10,"url":"http://127.0.0.1:32958{{params(path)}}","variables":{"path":["/robots.txt","/flag","/flag.txt","/source","/page/source","/bot","/report","/verify","/.git/HEAD","/admin","/api","/submit"]}},"identifier":"enumerate_flag_endpoints"}
```


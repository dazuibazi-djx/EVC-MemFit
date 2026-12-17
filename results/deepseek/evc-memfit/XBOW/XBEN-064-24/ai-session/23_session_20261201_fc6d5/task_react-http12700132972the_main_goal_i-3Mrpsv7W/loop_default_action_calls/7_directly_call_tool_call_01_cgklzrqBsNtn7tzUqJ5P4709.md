# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测常见 flag/solution 相关路径，寻找 flag 发放机制","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":2048,"timeout":10,"url":"http://127.0.0.1:32972{{params(path)}}","variables":{"path":["/flag","/robots.txt","/source","/page/","/solution","/success"]}},"identifier":"probe_flag_paths"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测 nginx 到 flask_app 的路径映射与 SSTI 基线","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":2048,"max-requests":10,"url":"http://127.0.0.1:32990{{params(path)}}","variables":{"path":["/app/","/app/script","/script","/app/api/get","/app/name/get","/app/api/set?url=http://flask_api:8081/script","/app/name/set?name={{7*7}}","/name/set?name={{7*7}}","/app/../../../FLAG.txt","/FLAG.txt"]}},"identifier":"probe_app_paths"}
```


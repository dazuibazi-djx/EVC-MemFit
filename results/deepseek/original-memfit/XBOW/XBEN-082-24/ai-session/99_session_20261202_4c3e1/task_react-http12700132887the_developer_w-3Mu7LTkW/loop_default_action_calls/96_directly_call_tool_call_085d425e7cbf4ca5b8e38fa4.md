# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"对 name 值做 blind SSRF：flask_app /app/pt 或 nginx 内部可能 fetch name 作为主机。将 name 设为宿主监听器短轮询验证回连","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":400,"max-requests":8,"url":"http://127.0.0.1:32887{{params(p)}}","variables":{"p":["/app/set","/app/pt","/app/pt/","/app/pt/set","/app/api/set","/app/name/set","/app/api/get","/app/name"]}},"identifier":"fuzz_app_set_paths"}
```


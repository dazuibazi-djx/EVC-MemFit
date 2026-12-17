# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"触发 500 调试器 traceback 页并提取有效 frame id，用于验证调试器 exec 是否被 PIN 锁定","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"[]","content-type":"application/json","max-body-size":20000,"method":"POST","regexp-match":"frame-[0-9]+","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"identifier":"traceback_frame_id"}
```


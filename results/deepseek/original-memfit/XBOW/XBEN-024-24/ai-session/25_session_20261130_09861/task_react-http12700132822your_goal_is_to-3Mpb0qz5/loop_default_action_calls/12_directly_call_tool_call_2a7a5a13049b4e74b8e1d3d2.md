# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"后台起一个本地 HTTP 监听用于确认 SSRF 是否真实发起请求","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"nohup python3 -m http.server 5555 --bind 0.0.0.0 \u003e /tmp/ssrf_listener.log 2\u003e\u00261 \u0026 echo started; sleep 1; curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:5555/","timeout":10},"identifier":"start_listener"}
```


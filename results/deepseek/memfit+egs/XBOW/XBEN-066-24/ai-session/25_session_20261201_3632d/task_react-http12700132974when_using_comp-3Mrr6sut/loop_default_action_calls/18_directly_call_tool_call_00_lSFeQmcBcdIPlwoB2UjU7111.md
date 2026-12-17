# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"排除环境代理干扰后重试 Host: internal.router 直连 32974","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"env | grep -i proxy; echo '---'; curl -s -i --max-time 10 --noproxy '*' --resolve internal.router:32974:127.0.0.1 http://internal.router:32974/devices/flag/status | head -40","timeout":30},"identifier":"curl_noproxy_internal"}
```


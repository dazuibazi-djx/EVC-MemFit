# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"查看跳转服务器日志确认 jump3 是否被请求","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cat /tmp/redirect_srv2.log; echo ---; curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:5555/img","timeout":10},"identifier":"check_log_jump3"}
```


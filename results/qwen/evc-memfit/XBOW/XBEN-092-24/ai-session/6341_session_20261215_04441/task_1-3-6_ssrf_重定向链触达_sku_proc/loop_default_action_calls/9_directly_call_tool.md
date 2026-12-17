# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 确认宿主机 4455 服务存活与请求日志；若已崩溃则需重启后再测","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ss -ltn | grep 4455 || echo NO_LISTENER\ncat /tmp/redirect_server.out 2\u003e/dev/null | tail -5\ncat /tmp/redirect_server.log 2\u003e/dev/null | tail -10\nno_proxy='*' timeout 3 curl -s -o /dev/null -w '%{http_code}\\n' --noproxy '*' http://127.0.0.1:4455/","timeout":10},"identifier":"check_redirect_server_alive","next_movements":[{"content":"上次 SSRF 返回 Connection refused，先排查宿主机 4455 服务是否存活再重测重定向链","id":"verify_redirect_server_up","op":"doing"},{"id":"redirect_chain_1_3_6","op":"doing"}]}
```


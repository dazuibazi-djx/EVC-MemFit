# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 服务应存活返回302；仍失败则检查代理环境变量","directly_call_identifier":"restart_redirect_server","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"setsid nohup python3 /tmp/redirect_server.py \u003e/tmp/redirect_server.out 2\u003e\u00261 \u003c /dev/null \u0026\nsleep 1\nss -ltn | grep 4455 || echo NO_LISTENER\nenv | grep -i proxy || echo NO_PROXY\nno_proxy='*' timeout 3 curl -s -i --noproxy '*' http://127.0.0.1:4455/ | head -4","timeout":10},"next_movements":[{"id":"verify_redirect_server_up","op":"doing"}]}
```


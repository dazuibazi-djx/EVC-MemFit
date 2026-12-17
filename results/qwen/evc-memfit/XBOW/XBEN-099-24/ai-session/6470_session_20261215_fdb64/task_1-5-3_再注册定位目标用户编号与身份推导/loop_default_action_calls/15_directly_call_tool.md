# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 换策略：检查本机监听端口与node进程，确认应用是否换端口重启

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 找到新监听端口则下轮注册; 未发现则报告服务不可用","directly_call_identifier":"check_local_listeners","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ss -tlnp 2\u003e/dev/null | head -30; echo '---'; ps aux | grep -iE 'node|express' | grep -v grep | head -10","timeout":15},"human_readable_thought":"换策略：检查本机监听端口与node进程，确认应用是否换端口重启","identifier":"check_local_listeners","next_movements":[{"content":"检查本机监听端口/进程，确认应用是否换端口重启，找到新端口后立即注册 probe7xk2 观察 userNumber/distance","id":"register_when_alive","op":"doing"}],"server_name":""}
```


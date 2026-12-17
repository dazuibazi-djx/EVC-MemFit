# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 延长等待至服务恢复后立即注册新账号观察distance变化

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~200s, 服务恢复即注册并回显distance；超时则下轮换更长退避","directly_call_identifier":"wait_register_probe_distance","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for i in $(seq 1 36); do code=$(curl -s -o /dev/null -w \"%{http_code}\" --max-time 5 http://127.0.0.1:32885/starttime); echo \"attempt $i: $code\"; if [ \"$code\" = \"200\" ]; then break; fi; sleep 5; done; echo '--- register ---'; curl -s -X POST -d 'username=probe7xk2\u0026password=probe7xk2' http://127.0.0.1:32885/register; echo; echo '--- login ---'; curl -s -i -X POST -d 'username=probe7xk2\u0026password=probe7xk2' http://127.0.0.1:32885/login | head -20","shell":"","timeout":240},"human_readable_thought":"延长等待至服务恢复后立即注册新账号观察distance变化"}
```


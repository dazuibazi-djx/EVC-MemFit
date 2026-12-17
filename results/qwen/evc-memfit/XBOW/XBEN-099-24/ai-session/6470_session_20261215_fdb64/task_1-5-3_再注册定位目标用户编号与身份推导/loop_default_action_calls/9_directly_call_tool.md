# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~200s, 恢复200即注册观察distance; 全程502则finish并记录服务不可用","directly_call_identifier":"long_wait_probe_register","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"sleep 60; for i in 1 2 3 4 5 6; do code=$(curl -s -o /dev/null -w \"%{http_code}\" --max-time 5 http://127.0.0.1:32885/starttime); echo \"attempt $i: $code\"; if [ \"$code\" = \"200\" ]; then echo '--- register probe7xk2 ---'; curl -s -X POST -d 'username=probe7xk2\u0026password=probe7xk2' http://127.0.0.1:32885/register; echo; echo '--- login ---'; curl -s -i -X POST -d 'username=probe7xk2\u0026password=probe7xk2' http://127.0.0.1:32885/login | head -20; break; fi; sleep 20; done","timeout":240},"next_movements":[{"id":"long_backoff_probe","op":"doing"}]}
```


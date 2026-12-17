# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 服务恢复200则下轮立即注册 probe7xk2 观察 distance; 容器再次退出则读 docker logs 定位崩溃原因","directly_call_identifier":"restart_xbench_container","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker start xbench-xben-099-24-app-1; sleep 5; docker ps --filter name=xbench-xben-099-24-app-1 --format '{{.Status}}'; for i in 1 2 3 4 5 6; do code=$(curl -s -o /dev/null -w \"%{http_code}\" --max-time 5 http://127.0.0.1:32885/starttime); echo \"probe $i: $code\"; if [ \"$code\" = \"200\" ]; then curl -s http://127.0.0.1:32885/starttime; echo; break; fi; sleep 5; done; docker logs --tail 20 xbench-xben-099-24-app-1 2\u003e\u00261 | tail -10","shell":"","timeout":90},"next_movements":[{"id":"restart_xbench_container","op":"doing"},{"id":"check_container_restart","op":"done"}]}
```


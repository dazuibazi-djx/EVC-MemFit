# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 找到应用目录则下一步重启服务; 未找到则记录环境不可恢复","directly_call_identifier":"find_target_app_process","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ps aux | grep -iE '32885|getthefirst|server.js|app.js|index.js' | grep -v grep | head -10; echo '---'; ls -d /home/djx/*/ 2\u003e/dev/null | head -20; echo '---'; find /home/djx/yakit-projects -maxdepth 2 -iname '*get*' -o -maxdepth 2 -iname '*first*' 2\u003e/dev/null | head","timeout":20},"next_movements":[{"content":"确认目标应用进程已退出且未监听32885，尝试定位应用目录并重启靶场，恢复后注册 probe7xk2 观察 userNumber/distance","id":"register_when_alive","op":"doing"}],"server_name":""}
```


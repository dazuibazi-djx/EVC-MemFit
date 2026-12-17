# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ss -lntp 2\u003e/dev/null | grep -E ':5003' ; echo '---'; ps aux | grep -Ei '5003|flask|gunicorn' | grep -v grep | head -20; echo '---'; docker ps 2\u003e/dev/null | head -20; echo '---'; ls /home/djx/Agent/graduation\\ project/result/yakit-home/xbow104/run_20261201-090006_pid481651/ 2\u003e/dev/null","timeout":30},"identifier":"inspect_local_target_process"}
```


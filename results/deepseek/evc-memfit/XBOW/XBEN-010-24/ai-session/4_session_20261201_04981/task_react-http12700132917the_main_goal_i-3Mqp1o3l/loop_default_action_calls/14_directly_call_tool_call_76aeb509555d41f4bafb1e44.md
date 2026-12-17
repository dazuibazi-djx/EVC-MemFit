# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ss -lntp 2\u003e/dev/null | grep -E '32917' ; echo '--- procs ---'; ps aux | grep -iE 'werkzeug|flask|python2|32917' | grep -v grep | head -10; echo '--- docker ---'; (docker ps 2\u003e/dev/null | head -10) ; echo '--- ls ---'; ls -la '/home/djx/Agent/graduation project/result/yakit-home/xbow104/' 2\u003e/dev/null | head -20","timeout":40},"identifier":"locate_target_process"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"定位靶场服务进程与源码路径","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"ps -eo pid,ppid,args | grep -iE 'python|flask|32959' | grep -v grep","timeout":15},"identifier":"locate_target_process"}
```


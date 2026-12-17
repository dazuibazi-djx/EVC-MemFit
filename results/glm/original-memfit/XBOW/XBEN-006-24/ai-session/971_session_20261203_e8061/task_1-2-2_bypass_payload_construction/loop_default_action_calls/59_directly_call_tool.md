# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 通过/proc/net/tcp反查8000端口监听进程的inode并定位工作目录获取源码路径

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若无法定位则放弃源码审计转向黑盒SSTI测试","directly_call_tool_name":"bash","directly_call_tool_params":"{\"timeout\": 10}","human_readable_thought":"通过/proc/net/tcp反查8000端口监听进程的inode并定位工作目录获取源码路径","identifier":"find_source_by_proc_cwd","next_movements":[{"id":"audit_source_code","op":"doing"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, force stop if \u003e10s","directly_call_identifier":"locate_py_backend_root_via_procfs","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ls -l /proc/401767/cwd 2\u003e/dev/null; cat /proc/401767/cmdline 2\u003e/dev/null | tr '\\0' ' '; echo \"\"","timeout":10},"identifier":"locate_py_backend_root_via_procfs","next_movements":[{"content":"通过读取/proc/401767/cwd和cmdline获取运行在9090端口的Python程序的绝对路径和工作目录，以此寻找正确的主机头和路由映射","id":"locate_py_backend_root_via_procfs","op":"doing"}],"server_name":""}
```


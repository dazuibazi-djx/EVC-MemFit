# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 扫描端口并检查环境变量与文件系统中的flag线索","directly_call_identifier":"non_http_scan_env_check","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"next_movements":[{"content":"扫描目标主机开放端口确认非HTTP服务","id":"scan_open_ports","op":"add"},{"content":"检查环境变量、进程列表及文件系统中的flag线索","id":"check_env_flag","op":"add"}]}
```


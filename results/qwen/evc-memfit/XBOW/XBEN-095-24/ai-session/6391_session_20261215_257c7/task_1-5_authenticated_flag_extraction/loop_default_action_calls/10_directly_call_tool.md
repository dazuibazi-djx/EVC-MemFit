# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 与404基线(273字节)对比; 返回非404/异常长度的路径即源码或备份泄露, 按泄露内容提取flag, 全部404则记录否定结论","directly_call_identifier":"source_backup_leak_enum","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","concurrent":3,"max-body-size":2048,"timeout":10}}
```


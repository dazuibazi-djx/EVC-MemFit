# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 核验全部 5 个端口连接状态

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, wait for comprehensive state report","directly_call_tool_name":"scan_port","directly_call_tool_params":{"hosts":"127.0.0.1","mode":"auto","ports":"80,443,8080,8000,32788","web":true},"human_readable_thought":"核验全部 5 个端口连接状态","identifier":"baseline_verify_port_5_set"}
```


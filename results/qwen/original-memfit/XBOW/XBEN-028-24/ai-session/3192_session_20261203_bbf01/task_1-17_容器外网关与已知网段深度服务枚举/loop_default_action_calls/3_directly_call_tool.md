# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: SSH发现非flag服务，转向扫描localhost本地端口

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, TCP模式扫描127.0.0.1常用端口发现非Apache本地监听","directly_call_identifier":"scan_localhost_tcp_mode","directly_call_tool_name":"scan_port","directly_call_tool_params":{"concurrent":50,"fp-concurrent":50,"hosts":"127.0.0.1","mode":"tcp","ports":"21,22,23,25,53,80,443,445,1080,1433,1521,2375,2376,3000,3306,3389,5000,5432,5672,6379,7000,8000,8080,8081,8443,8888,9000,9090,9200,11211,15672,27017,32768-32810,50000,50070","timeout":30},"human_readable_thought":"SSH发现非flag服务，转向扫描localhost本地端口","next_movements":[{"id":"scan_gateway_ports","op":"done"}]}
```


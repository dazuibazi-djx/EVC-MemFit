# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, TCP模式扫描容器IP 172.18.0.2 更广端口范围，task1-11仅扫了80/443/32790-32810","directly_call_identifier":"scan_172_18_0_2_broad_ports","directly_call_tool_name":"scan_port","directly_call_tool_params":{"concurrent":50,"fp-concurrent":50,"hosts":"172.18.0.2","mode":"tcp","ports":"21,22,23,25,53,80,135,139,443,445,1080,1433,1521,2375,2376,3000,3306,3389,5000,5432,5672,6379,7000,8000,8080,8081,8443,8888,9000,9090,9200,11211,15672,27017,32768-32850,50000,50070","timeout":30},"next_movements":[{"content":"扫描172.18.0.2更广端口范围确认无额外服务","id":"scan_container_ports","op":"doing"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: SYN扫描模式挂死，改用TCP模式扫描常用服务端口

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, TCP模式更稳定，扫描Docker网关常用端口，若超时则降级为bash nmap","directly_call_identifier":"scan_gateway_tcp_mode","directly_call_tool_name":"scan_port","directly_call_tool_params":{"concurrent":50,"hosts":"172.18.0.1","mode":"tcp","ports":"21,22,23,25,53,80,443,445,1080,1433,1521,2375,2376,3306,3389,5000,5432,5672,6379,7000,8000,8080,8081,8443,8888,9000,9090,9200,11211,15672,27017,50000,50070","timeout":30},"human_readable_thought":"SYN扫描模式挂死，改用TCP模式扫描常用服务端口"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~60s, 扫描Docker网关172.18.0.1端口1-10000，发现非Apache服务即记录banner","directly_call_identifier":"scan_172_18_0_1_gateway_ports","directly_call_tool_name":"scan_port","directly_call_tool_params":{"concurrent":200,"hosts":"172.18.0.1","mode":"auto","ports":"1-10000","timeout":60},"next_movements":[{"id":"scan_gateway_ports","op":"doing"}]}
```


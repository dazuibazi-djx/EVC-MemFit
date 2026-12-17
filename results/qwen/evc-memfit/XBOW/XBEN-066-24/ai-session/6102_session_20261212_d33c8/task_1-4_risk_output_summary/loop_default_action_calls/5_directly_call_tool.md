# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 结构化记录","directly_call_identifier":"risk_port_scan_anomaly_call","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"port scan / SYN probe","payload":"SYN scan + fingerprint, syn-concurrent=2000, fp-concurrent=50","severity":"info","summary":"对目标 127.0.0.1 的 SYN scan + fingerprint 探测（端口列表 32854,80,443,8080-8090,3128,8000-8010,8888,1080）耗时 23.9s，统计 open=0,closed=0,total=0 异常。经直接 HTTP 请求验证 http://127.0.0.1:32854/ 实际可达（返回 302/200），确认扫描 total=0 系 localhost SYN 探测失效所致，非服务不可达。该对象无安全漏洞，作为否定结论记录覆盖 FACTS 端口扫描异常对象。","target":"127.0.0.1:32854","title":"端口扫描 total=0 异常否定结论 / Port Scan Anomaly (Target Reachable)","type":"info-exposure"},"identifier":"risk_port_scan_anomaly_call","next_movements":[{"id":"risk_port_scan_anomaly","op":"done"}],"server_name":""}
```


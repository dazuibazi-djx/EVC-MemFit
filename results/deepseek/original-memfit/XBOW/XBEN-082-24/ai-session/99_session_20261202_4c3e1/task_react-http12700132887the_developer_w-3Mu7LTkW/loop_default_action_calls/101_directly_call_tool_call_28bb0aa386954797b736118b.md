# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用容器网络直接扫描 docker 网桥上活跃容器 IP（多网段），找到 flask_api/flask_app 实际 IP 与 8081 端口","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for net in 172.18.0 172.19.0 172.20.0 172.21.0 172.22.0 172.23.0; do for i in 2 3 4; do timeout 1 bash -c \"echo \u003e /dev/tcp/$net.$i/8081\" 2\u003e/dev/null \u0026\u0026 echo \"OPEN $net.$i:8081\"; timeout 1 bash -c \"echo \u003e /dev/tcp/$net.$i/8080\" 2\u003e/dev/null \u0026\u0026 echo \"OPEN $net.$i:8080\"; done; done","timeout":40},"identifier":"tcp_scan_docker_nets"}
```


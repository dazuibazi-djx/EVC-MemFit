# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~60s, 对 7 主机做 19 端口全网格 TCP connect 探测,落地结构化 per-IP/port open|closed 表","directly_call_identifier":"tcp_connect_7_alive_ad_full_grid","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":75},"next_movements":[{"content":"对 192.168.56.0/24 全 254 IP × 19 AD 端口做 TCP connect,产出 open|closed 结构化表落地 evidence_tcp_connect.txt","id":"tcp_connect_full_254_grid","op":"add"},{"content":"对 7 个 ICMP 存活 IP (192.168.56.1/10/11/12/22/23/100) 做 19 AD 端口 × 7 IP 全网格 TCP connect (1s 超时)","id":"tcp_connect_7_alive_first","op":"doing"}]}
```


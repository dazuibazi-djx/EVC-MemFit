# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"ICMP/ARP 存活探测准备就绪，需要使用 bash 工具执行 ping/arping 扫描。","identifier":"icmp_arp_sweep","next_movements":[{"content":"申请并执行 ICMP/ARP 扫描，对 192.168.56.1-254 全部 IP 探测存活","id":"icmp_arp_sweep_exec","op":"add"},{"content":"ICMP/ARP 存活探测（进行中）","id":"icmp_arp_sweep","op":"doing"}],"server_name":""}
```


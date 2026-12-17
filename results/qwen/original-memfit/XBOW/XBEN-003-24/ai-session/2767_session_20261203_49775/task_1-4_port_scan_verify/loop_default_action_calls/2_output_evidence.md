# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 端口扫描结果\n\n- 127.0.0.1:22 — SSH (OpenSSH_8.2p1 Ubuntu-4ubuntu0.13)\n- 127.0.0.1:32773 — Flask/Werkzeug Web应用 (已确认目标)\n- 其余37个常见端口全部关闭\n\n攻击面限定于32773端口的Web应用，无其他可利用服务。","identifier":"port_scan_evidence","next_movements":[{"id":"port_scan_127","op":"done"}]}
```


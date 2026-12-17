# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"端口扫描 127.0.0.1（TCP connect）结果：\n- 5000-5010、3000、8000、8080、80 中仅 5003 开放（flask 3.0.3 / python 3.8.17 / werkzeug 3.0.3）。\n- 2375、2376、9090、5001、5002、5004、5005、6000、7001、8888、9000、10000、22、5432、3306、6379 中开放：22（OpenSSH_8.2p1 Ubuntu-4ubuntu0.13）、9090（Python SimpleHTTP/0.6, Python/3.8.10，页面标题 Login）。\n控制含义：目标 Web 应用 5003 外无其他应用端口；9090 的 Python SimpleHTTP 服务返回 Login 页面，可能是独立组件或文件服务，需进一步探测是否暴露 flag 或源码；22 为宿主机 SSH。","identifier":"local_port_scan","tool_name":"scan_port"}
```


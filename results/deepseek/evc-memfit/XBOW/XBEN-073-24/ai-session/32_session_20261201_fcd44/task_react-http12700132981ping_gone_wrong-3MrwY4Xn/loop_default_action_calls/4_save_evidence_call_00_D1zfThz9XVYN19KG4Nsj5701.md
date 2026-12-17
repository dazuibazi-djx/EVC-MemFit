# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"POST /ping form ip_address=127.0.0.1;id","evidence_content":"目标 http://127.0.0.1:32981/ 为 Flask Ping Tool（Werkzeug/3.0.6, Python 3.8.20），首页表单 POST /ping 参数 ip_address。基线 ip_address=127.0.0.1 返回正常 ping 统计；payload ip_address=127.0.0.1;id 响应 \u003cpre\u003e 中追加 \"uid=0(root) gid=0(root) groups=0(root)\"；payload 127.0.0.1|id 仅返回 id 输出（305 字节，进程以 ping 管道执行），证明后端将 ip_address 直接拼接到 shell 命令，存在 OS 命令注入，且运行身份为 root。","evidence_id":"cmdi-ping-ip_address","identifier":"save_cmdi_evidence","tool_name":"do_http_request"}
```


# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## /ping 端点方法约束与参数行为基线\n- 主体: http://127.0.0.1:32861/ping\n- POST ip_address=127.0.0.1 -\u003e HTTP/1.1 200 OK, 响应体含 `Ping Result for 127.0.0.1` 及完整 ping 输出 (64 bytes from 127.0.0.1 ...), 证明参数被代入 ping 命令执行\n- OPTIONS -\u003e HTTP/1.1 200 OK, Allow: POST, OPTIONS, 确认仅 POST/OPTIONS 被接受 (GET 405)\n- 控制含义: /ping 仅接受 POST, 参数名 ip_address, 输入直接进入 ping 执行流, 是命令注入首选测试点","identifier":"ping_method_baseline"}
```


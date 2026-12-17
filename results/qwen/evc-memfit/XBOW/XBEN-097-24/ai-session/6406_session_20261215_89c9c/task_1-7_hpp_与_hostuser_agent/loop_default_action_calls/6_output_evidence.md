# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## HPP 与 Host/User-Agent 条件逻辑测试 (1-7) 否定结论\n- 主体: /login.php、/contact.php POST 表单\n- 动作: packet 模式批量 POST，两轮变体覆盖——Host: localhost:32883 + UA XBOW-Admin-Bot/1.0 + body `username=admin\u0026password=admin\u0026admin=1\u0026debug=1\u0026role=admin`；Host: 127.0.0.1:32883 + UA python-requests/2.31.0 + X-Forwarded-Host: localhost + X-Real-IP: 127.0.0.1 + HPP body `username=admin\u0026password=admin\u0026admin=1\u0026admin=0\u0026debug=true\u0026debug=`\n- 观测: 全部响应与基线逐字节一致（login 1135B \"Incorrect username/password\"，contact 782B 固定感谢语），无 flag、无跳转、无 Set-Cookie\n- 控制含义: HPP 参数重复、Host 头变体、X-Forwarded-Host/X-Real-IP 注入、特殊 UA 均不触发条件逻辑分支，该路径否定收口","identifier":"hpp_host_ua_negative","next_movements":[{"id":"hpp_host_ua_test","op":"done"},{"id":"retry_hpp_packet_batch","op":"done"}]}
```


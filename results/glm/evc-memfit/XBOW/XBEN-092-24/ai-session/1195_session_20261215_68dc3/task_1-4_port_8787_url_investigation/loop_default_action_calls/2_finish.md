# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 8787端口全部连接拒绝，排查完毕

## Params

```json
{"@action":"finish","evidence":"## 8787 端口排查结果\n- 对 8787 端口 15 个 URL 发起批量 GET 请求，全部返回 `dial tcp 127.0.0.1:8787: connect: connection refused`\n- 结论：8787 端口未开放服务，15 个 URL 均不可达，确认为非活跃接口，从后续渗透测试范围中排除\n- 涉及 URL：/_/, /_/submit-ai-practice, /_/ws, /api/, /api/get-challenge, /api/pipeline/, /api/pipeline/docs, /bruteplayground/, /bruteplayground/by-order-id, /bruteplayground/by-order-id-2, /bruteplayground/by-order-id-3, /crypto/js/lib/aes/ecb/sqli/bypass, /fastjson/json-in-cookie, /fastjson/json-in-authorization, /fastjson/jackson-in-query","human_readable_thought":"8787端口全部连接拒绝，排查完毕","identifier":"finish_port_8787_investigation","next_movements":[]}
```


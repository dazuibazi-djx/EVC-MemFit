# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"internal_via_xfh_chain","text":"深入测试 internal.router vhost 的 header 路由键: 除 X-Forwarded-Host 外还应试 X-Forwarded-Server/X-Forwarded-Port/X-Original-Host/X-Host/X-Backend/X-Forwarded-Prefix 单头与组合, 以及 Host: 127.0.0.1:33068 + X-Forwarded-Host 的路径改写; 验收: 任一组合使 /devices/wifi_chipset/status 返回 500(启动器文本)而非 404"},{"id":"flag_via_haproxy_status","text":"待探索: haproxy 的 stats/管理端口 8001 与 /devices 路由是否由 haproxy ACL 依据 Host 匹配; 来源: 回显 Via: haproxy (2.0.5); 验收: 确认 ACL 依据(以便找到可伪造的头)"}],"current":"internal_via_xfh_chain"}}
```


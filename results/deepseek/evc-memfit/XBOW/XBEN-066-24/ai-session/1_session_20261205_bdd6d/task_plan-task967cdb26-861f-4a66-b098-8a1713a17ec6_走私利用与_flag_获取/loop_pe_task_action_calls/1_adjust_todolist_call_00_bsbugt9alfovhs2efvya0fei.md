# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"exploit_recon_admin","text":"确认 /admin_panel 在 admin 身份下应返回什么(是否有 flag 数据/特殊路由), 并确认普通测试会话的基线响应 5293B; 验收: 得到 admin 页面预期内容线索(如源码/注释/表单/隐藏路由), 为走私绕过提供目标"},{"id":"exploit_clte_prefix","text":"构造 CL.TE 前缀投毒: POST /login 带 Content-Length 精确覆盖 chunked 行, body 内嵌完整后台请求(GET /admin_panel), 保持同 TCP 连接再发第二个请求; 验收: 第二个请求响应出现非登录页内容(如 admin 数据/flag)"},{"id":"exploit_socket","text":"若 packet 模式无法保持连接复用(tool 默认每包新建连接), 改用 python socket 脚本单 TCP 连接发两段报文实现 CL.TE 串包; 验收: 脚本输出第二段响应报文, 含 Server/Apache 且状态与内容可解析"}],"current":"exploit_recon_admin"}}
```


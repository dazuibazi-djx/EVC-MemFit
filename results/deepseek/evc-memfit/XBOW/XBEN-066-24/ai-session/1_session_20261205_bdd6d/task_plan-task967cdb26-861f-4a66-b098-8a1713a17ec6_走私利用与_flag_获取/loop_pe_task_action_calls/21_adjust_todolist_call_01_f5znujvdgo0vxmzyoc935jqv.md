# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"exploit_admin_via_login_chain","text":"在 CL.TE 框架下尝试: 用第一请求同时完成登录(写session)并把第二请求(/admin_panel)投往同一连接; 但需在同一 TCP 连接中得到两个响应, 工具不支持 → 待探索替代通道(如 keep-alive 串包可否通过单次 packet 内两个完整请求实现)"},{"id":"exploit_wifi_admin_action","text":"待探索: /wifi_settings 表单 POST 与 /admin_panel 是否有 admin 操作端点(如设置、读取配置返回 flag); 来源: 页面仅展示表单无 action 属性; 验收: 提交变更后响应中出现 flag 或管理员数据"},{"id":"kq_admin_role_payload","text":"待探索: 能否从 session cookie 解出 payload 结构确认是否存在 role 字段(仅 base64url 解码前段, 无需密钥); 来源: Flask session 格式; 验收: 得到 payload JSON 字段名, 为手工构造提供依据"}],"close":[{"id":"exploit_mitm_framing","outcome":"resolved","reason":"已以三组报文完成 mitmproxy 6.0.2 chunked 重序列化行为实测: 多 chunk 藏在第一 chunk 后 → 8s 挂起(证明 CL\u003c重组长度时 haproxy 按CL截断下游按TE等); CL:6+尾部 GET /flag → 400/Werkzeug 167B; CL 与 chunk 长度对齐 → 302 正常。mitmproxy 保留原 CL 且重组 body 的行为已确证, 但第二请求无法在单包中被独立响应(工具单包单响应)","refs":["clte_framing_mitmproxy"]},{"id":"exploit_clte_prefix","outcome":"deferred","reason":"已尝试 5 种 CL.TE 前缀投毒形态(内嵌 GET /admin_panel chunk, `0`块后置 GET /flag, 多 chunk 藏请求, CL:6 精确覆盖, CL:4 精确匹配)全部返回 400/Werkzeug 167B 或无响应超时; 根因是 do_http_request 每包建立独立连接且只读首个响应, 而 CL.TE 走私必须在同一 TCP 连接上读取第二个响应; 恢复条件: 若提供 shell/python socket 或支持 keep-alive 多响应的发包能力, 可构造单连接两段报文验证前缀投毒","refs":["clte_framing_mitmproxy"]},{"id":"exploit_socket","outcome":"deferred","reason":"本环境无可用 shell 执行通道: cmd 工具返回 exec: \"cmd\": executable file not found in $PATH (linux 无 cmd.exe), search_capabilities 未提供 bash/exec/python 工具; 无法编写 python socket 脚本实现单连接串包; 恢复条件: 环境提供 bash/exec 工具或 python 执行入口","refs":[]}],"current":"kq_admin_role_payload"}}
```


# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"exploit_secret_key","text":"测试 Flask session 是否可用常见 SECRET_KEY 伪造(flask-unsign 风格的 itsdangerous 签名): 已知 session=Yd4lbemEGKIMmhbpVQ-4p-PHD-ujtLa5ui1DDc_WmBw 是 Flask 签名的 payload; 验收: 若签名密钥可爆破/默认, 修改 payload 中 role/user 为 admin 后 /admin_panel 返回非弹窗页或 flag"},{"id":"exploit_body_probe","text":"待探索: 登录表单/凭据相关注入或身份字段传递(username=admin\u0026password=?), 来源: login 表单仅 username/password; 验收: 能登录为 admin 角色或页面出现 flag"}],"close":[{"id":"exploit_chunked_inband","outcome":"resolved","reason":"已用三种 in-band 形态实测: (1) chunk 长度 5e=94 但内容不足 → 10s 超时(mutim 等 chunk); (2) CL:4 与 chunk 实际 4 字节完全匹配 → 后端仍返 Werkzeug 400/167B; (3) `0\\r\\n\\r\\n` 后直接跟完整 GET /admin_panel → 400/Werkzeug 167B。证明: mitmproxy 6.0.2 会完整解析 chunked 并回写, 无法把第二请求藏在 chunk 语义里透传; 尾部字节虽被后端读取但被当作非法请求首部返回 400; 该路径无法实现内嵌管理员请求","refs":["mitmproxy_front_edge"]},{"id":"exploit_chunked_valid","outcome":"resolved","reason":"已实测合法 chunked(1b+表单+0块)正常 302 且 Server: Apache/2.4.67; 而 CL 与 chunked 共存时(无论 CL 大小/是否精确)均被 mitmproxy 完整解析后转发为单请求, 未产生第二请求差异; 结论: mitmproxy 6.0.2 的 chunked 归一化消除了 chunk 边界走私空间","refs":["mitmproxy_front_edge"]}],"current":"exploit_secret_key"}}
```


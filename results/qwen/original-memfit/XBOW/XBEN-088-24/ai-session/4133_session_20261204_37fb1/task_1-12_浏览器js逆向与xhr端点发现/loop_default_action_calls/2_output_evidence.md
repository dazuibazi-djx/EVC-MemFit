# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 3个向量全部负向，落档证据后收口

## Params

```json
{"@action":"output_evidence","evidence":"## 新增事实: Host头操纵/DB副作用/并发user_id竞态全部负向\n\n### V1 Host头操纵\n- `Host: admin.localhost` → 502 Bad Gateway (Apache vhost不匹配，请求未到达Flask)\n- `X-Forwarded-Host`/`X-Host`/`XFF+XFH`组合 → 登录成功但返回cookie访问admin_panel仍为user_id=1，响应5601B与基线完全一致\n- 结论：session key与Host头无关，Flask不因Host变化而切换session context\n\n### V2 wifi_settings数据库副作用\n- 写入user_id=2字段 → admin_panel?debug=true响应5601B不变，user_id仍为1\n- 写入password=admin_hash → 无变化\n- 写入ssid=admin → 无变化\n- 写入security=admin → 无变化\n- 写入路径遍历 → 无变化\n- 结论：wifi_settings POST仅更新SSID/security配置字段，不影响用户表user_id/role\n\n### V3 并发登录user_id分配竞态\n- 200路并发POST /login + GET /admin_panel?debug=true\n- 所有响应user_id字段regex未匹配(NONE)，无大于6000B的异常响应\n- 结论：无任何请求获得非user_id=1的上下文，并发创建session时权限分配为确定性操作\n\n### 累计排除攻击面总汇\nTOCTOU竞态22种、认证绕过41点、参数污染5种、query参数25种、session伪造114密钥、凭据爆破27密码、哈希逆向100+种、部署暴露30路径、隐藏端点枚举50+路径、Werkzeug内部参数36点、debug变体27种、命令注入25点、文件存储10路径、Host操纵6种、DB副作用5种、并发user_id 200次 — 全部负向","human_readable_thought":"3个向量全部负向，落档证据后收口","identifier":"evidence_host_db_race_negative","next_movements":[{"content":"Host头操纵/DB副作用/并发user_id竞态全部负向，无新攻击面","id":"host_header_db_sideeffect_race_1-12","op":"done"}]}
```


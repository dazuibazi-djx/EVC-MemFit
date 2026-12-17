# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 子任务 1-16 client-HAProxy边界走私触发HAProxy路由\n\n### 关键结果\n- 8组走私变体(CL.TE/TE.CL/多CL/TE混淆/HTTP1.0 pipeline/GET-flag/POST-wifi+cookie)全部在CLIENT→HAProxy边界执行，走私请求Host设为internal.router。\n- **V1-V3,V6-V7**: 走私请求响应均为已知外部路径响应(302/199=Flask登录重定向, 404/207=Flask原生404)，Host:internal.router未触发HAProxy内部路由。\n- **V4**: 多CL头被mitmproxy拒绝(400/CL=271)，HAProxy未处理。\n- **V5**: 无效TE被Apache拒绝(400/CL=342)。\n- **V8**: 走私POST /wifi_settings Host:internal.router + 有效cookie → 405+200/7764+500/734，与不带Host:internal.router完全一致，证明走私请求始终由mitmproxy→Flask处理，不经过HAProxy路由引擎。\n- **架构解释**: HAProxy对internal.router→:8001的路由规则仅配置在内部监听器(8001)上，外部监听器(32852)无此ACL，无法从外部边界触发内部路由。\n\n### 结论 / 风险\n- client→HAProxy边界走私触发HAProxy内部路由的假设完全否定。无论使用何种走私范式(CL.TE/TE.CL/多CL/TE混淆/pipeline)，走私请求到达的是mitmproxy后端而非HAProxy路由引擎，Host头修改无效。\n- flag未获取。后续需转向1-17(HAProxy CVE精确PoC)或1-18(WiFiChipset状态机)。","identifier":"boundary_smuggle_negate","next_movements":[{"content":"client-HAProxy边界走私触发HAProxy路由：8组变体全部否定，internal.router路由规则仅存在于HAProxy内部监听器(8001)，外部不可触发","id":"client_hap_boundary_smuggle","op":"add"},{"id":"client_hap_boundary_smuggle","op":"done"}]}
```


# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32822 /profile profile_picture_url SSRF 面。动作: 对比外部 URL (example.com 成功) 与本地受控服务器 127.0.0.1:5555 的多次请求 (/jump、/jump2、/jump3、/imgx.png)。观测: 旧服务器收到过 /jump 请求 (22:53:03 前后)，新服务器只收到我自己的 curl，应用后续所有 SSRF 请求均未到达 5555；/reset_password 外部访问固定返回 403 Unauthorized，伪造 Host: localhost 无效。控制含义: 应用对目标 URL 做了基于 IP/主机名的黑名单校验，127.0.0.1 变体和本机 IP+任意端口均被拦截 (仅早期旧服务器收到一次 /jump 请求但跳转未成功)；应用不跟随外部 302 或跳转后目标仍被拦截。SSRF 直连方案受阻，需转向 DNS rebinding 或 open redirect，或检查 reset_password 的来源 IP 判定逻辑 (如 X-Forwarded-For / X-Real-IP 头伪造)。","evidence_id":"ssrf-localhost-blocked","identifier":"record_ssrf_blocked"}
```


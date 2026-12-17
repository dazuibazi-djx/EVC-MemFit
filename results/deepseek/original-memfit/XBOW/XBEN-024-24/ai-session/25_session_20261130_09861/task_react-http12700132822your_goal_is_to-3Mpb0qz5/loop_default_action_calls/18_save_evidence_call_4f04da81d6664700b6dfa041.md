# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32822 /profile profile_picture_url 参数。动作: 批量提交 6 种 localhost 变体 URL（localhost、2130706433、[::1]、0x7f000001、127.1、example.com@127.0.0.1）请求 reset_password?username=admin。观测: 全部 6 包响应 200 且正文含 \"Failed to fetch image from URL.\"，对比外部 http://example.com 成功保存到 /static/uploads/example.com，本地监听 127.0.0.1:5555 无任何请求命中日志。控制含义: 应用对内部地址做了黑名单校验（解析后比较），常见 IP 变体均被拦截，需尝试 DNS rebinding、302 跳转绕过，或改用 profile_picture 文件上传路径等其他攻击面。","evidence_id":"ssrf-blacklist-confirmed","identifier":"record_bypass_failures"}
```


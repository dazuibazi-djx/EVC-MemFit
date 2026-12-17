# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 目标端口为SSH服务，当前GET请求子任务已完成

## Params

```json
{"@action":"finish","evidence":"## 根路径响应捕获结果\n- 主体: http://127.0.0.1:32802/\n- 动作: GET /\n- 观测: 响应 Banner 为 `SSH-2.0-OpenSSH_9.2p1 Debian-2+deb12u10`，Body 内容 `Invalid SSH identification string.`，body size: 0\n- 控制含义: 目标端口 32802 实际运行 SSH 服务而非 HTTP 服务；simple_crawler 返回 0 请求的原因已确认（协议不匹配）；后续凭证提取与认证测试需切换为 SSH 协议方向（如 brute ssh、banner_grab、ssh 客户端交互），HTTP 路径分析不再适用。","human_readable_thought":"目标端口为SSH服务，当前GET请求子任务已完成","identifier":"root_get_ssh_identified","next_movements":[{"id":"root_get_request","op":"done"}]}
```


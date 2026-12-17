# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32862（Apache/haproxy 2.0.5 + mitmproxy 6.0.2 + Flask，后端内部服务 172.23.0.3:80、172.23.0.5:8001）。动作: 确认 CL-TE 请求走私后，走私请求可直达内部代理链；直接访问 172.23.0.3:80（Host: internal.router）的 /devices 列出主芯片内部设备，访问 /devices/flag/status。观测: 返回 \"Flag: flag{c8653e63-3018-4dcb-8f8e-eb473ca2a2e4}\"。控制含义: 通过 CL-TE HTTP Request Smuggling 到达内部设备服务链并读取未受保护的 /devices/flag/status 接口，成功获取 flag。","evidence_id":"hrs-flag-obtained","identifier":"save_flag_evidence"}
```


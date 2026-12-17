# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"python3 raw socket to 127.0.0.1:32974 with POST /login, CL:4, TE: xchunked, chunked body smuggling GET /devices/flag/status Host: internal.router","evidence_content":"目标 http://127.0.0.1:32974/ 实际架构（docker ps + 抓包确认）：mitmproxy 6.0.2 reverse:http://haproxy:8001 (发布为 32974→8002) → haproxy 2.0.5，配置含 \"no option http-use-htx\"（回退 legacy HTTP 解码器）→ Apache 2.4.67 + Flask 双 vhost（默认 hrs_admin_router；Host: internal.router 命中 internal_router，含 /devices/flag/status 读取 /flag）。haproxy 按 hdr(host) -i internal.router 路由，命中 internal 后端时加 X-Forwarded-Host: internal.router / X-Upstream-Proxy: mitmproxy (6.0.2) / Via: haproxy (2.0.5)。\n关键解析差异（一手实验）：(1) mitmproxy 6.0.2 会把 Host 重写为 haproxy:8001，直接发送 Host: internal.router 只得到默认 vhost 404，无法直达内部路由；(2) mitmproxy 以 \"chunked\" 子串判定 TE、按 chunked 读取 body 并重新分块发送，同时原样保留客户端 Content-Length；(3) haproxy 2.0.5 legacy 仅精确识别 \"chunked\"/\"CHUNKED\"，对 \"xchunked\"、\"chunked;foo\"、VT/FF 污染值不识别并回退 Content-Length（对 haproxy:8001 直接测试：TE=xchunked + CL=6 时后端日志收到被截断的 \"ET /devices/cpu_arm/status\" 请求并返回 405，证明确实按 CL 消费 6 字节）。\n据此形成 CL.TE 走私：Content-Length 设为 mitmproxy 出站 chunk-size 行长度（如 \"54\\\\r\\\\n\"=4），body 为合法 chunk 且内容为完整走私请求，haproxy 只消费 CL 字节，剩余 chunk 内容被当作新请求解析，从而绕过 mitmproxy 的 Host 重写。","identifier":"hrs_chain_and_desync","tool_name":"bash"}
```


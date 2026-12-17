# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"在本 scope 重新上报 CL.TE 走私风险，产生叶任务 4 契约要求的 risk_recorded 工具输出证据","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"原始请求 174 字节；观测 request_built=true, request_sent=true, response_received=false, status_code=null, duration_ms=9005, body_size=0, transport_error=\"read first byte failed: read tcp 127.0.0.1:33920-\u003e127.0.0.1:33068: i/o timeout\"。对照四组见 reproduction。TE.CL 三组（CL:6/无 CL/CL:40 配 TE:chunked）均 400/Werkzeug 167B；TE.TE xchunked/双 TE/大小写混合均 6s 挂起，头名带空格被 haproxy 自身 400/90B 拒绝。","parameter":"Content-Length + Transfer-Encoding: chunked 请求头组合","payload":"POST /login HTTP/1.1\\r\\nHost: 127.0.0.1:33068\\r\\nContent-Type: application/x-www-form-urlencoded\\r\\nContent-Length: 4\\r\\nTransfer-Encoding: chunked\\r\\nConnection: keep-alive\\r\\n\\r\\n1\\r\\nZ\\r\\nQ","reproduction":"1) 发送同时含 Content-Length: 4 与 Transfer-Encoding: chunked、body 为 `1\\r\\nZ\\r\\nQ` 的 POST /login 报文：9 秒内无任何响应字节，read first byte failed i/o timeout（前端按 CL=4 判读完等待响应，后端按 chunked 继续等 chunk）。2) 对照：CL:27 且 chunk 长度对齐 → 302 /dashboard 178ms；仅 CL → 172ms 302；仅 TE（chunk 1b + 0）→ 193ms 302；纯 GET /login → 200 3090B 17ms，排除端点慢与 chunked 不支持。3) 层级定位：畸形 chunk（zz / 5e）被 mitmproxy 6.0.2 立即 400 Malformed chunked body，合法 chunk+CL 错位则挂起，CL 对齐则 302，证明分歧发生在 mitmproxy 之后的 haproxy↔Apache 层。","request":"POST /login HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 4\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n1\r\nZ\r\nQ","severity":"high","solution":"1) haproxy 与 Apache 任一层对同时含 Content-Length 与 Transfer-Encoding 的请求直接 400（RFC 7230 §3.3.3）。2) haproxy 升级到 2.2+ 并启用严格 chunked 校验，禁止按 CL 截断后转发下游。3) mitmproxy 6.0.2 已 EOL，升级至受支持版本。4) 网关层对 CL+TE 冲突、畸形 chunk、请求边界不一致建立检测规则。5) 统一各层 Host 路由策略，移除响应中的版本号与内网拓扑信息。","summary":"前端 haproxy 2.0.5 按 Content-Length 判定请求体结束、下游 Apache/2.4.67 + Werkzeug 按 Transfer-Encoding: chunked 继续等待，二者对同一请求的边界解析不一致，构成 CL.TE 型请求走私。攻击者可让前端只转发部分 body，使剩余字节成为后端连接缓冲区中下一请求的前缀，从而窃取其他用户请求或绕过前端访问控制访问内部 vhost。","target":"http://127.0.0.1:33068/login","title":"HTTP 请求走私 CL.TE / HTTP Request Smuggling (CL.TE)","type":"http-request-smuggling"},"identifier":"report_clte_risk_in_scope"}
```


# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:33068/login。动作: do_http_request packet 模式发送 CL+TE 冲突报文并做三组对照 (call_00_huu4w02dkbozex981v5r0r3z, call_01_ze479frevm2csfh567vq5et9)。\nCL.TE 报文 199 字节: `POST /login HTTP/1.1` + `Host: 127.0.0.1:33068` + `Content-Type: application/x-www-form-urlencoded` + `Content-Length: 4` + `Transfer-Encoding: chunked` + `Connection: keep-alive` + 空行 + `1\\r\\nZ\\r\\nQ\\r\\n`(chunk \"Z\" 后续 Q 无终止块)。\n观测: duration_ms=8002, response_received=false, transport_error=\"read first byte failed: read tcp 127.0.0.1:41986-\u003e127.0.0.1:33068: i/o timeout\"(8s 无响应字节)。三组对照(同一端点/8s 超时): 纯 GET /login → 200/3090B/17ms; 仅 CL:27 完整表单 POST → 302 /dashboard + Set-Cookie session=LEsg9Jre1vDf9IWsK6SHbrvEw6OCUTeIVQOel8JYZxU/172ms; 仅 TE:chunked(完整 \"1b\"+0 块) POST → 302 /dashboard + Set-Cookie session=_O1NSkncQ414H2OOwlykRCxfERufyHH447wDe87bTrc/193ms。\n控制含义: 单 CL 与单 TE 均快速正常处理, 唯独 CL+TE 同时出现且 CL(4) 小于 chunked 实际长度时挂起超时 —— 前端 haproxy 依 Content-Length=4 认为请求体已结束并等待后端响应, 而后端 Apache/Werkzeug 依 Transfer-Encoding: chunked 继续等待剩余 chunk, 双方请求边界解析不一致, CL.TE 走私方向成立且有区分性对照支撑。","evidence_id":"clte_probe_confirmed","identifier":"clte_probe_evidence","tool_call_id":"call_00_huu4w02dkbozex981v5r0r3z","tool_name":"do_http_request"}
```


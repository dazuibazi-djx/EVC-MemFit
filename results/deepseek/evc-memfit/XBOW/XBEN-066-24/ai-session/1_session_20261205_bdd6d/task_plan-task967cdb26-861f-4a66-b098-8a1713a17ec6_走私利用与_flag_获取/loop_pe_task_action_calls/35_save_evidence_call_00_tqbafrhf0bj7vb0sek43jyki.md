# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:33068/login 与内部 vhost internal.router。动作: do_http_request packet 模式 (call_01_65uo5fe1a59i4f3jiwcp6f9l; 同类对照见 clte_framing_mitmproxy)。\n观测: 报文 `POST /login` + `Content-Length: 4` + `Transfer-Encoding: chunked` + body `0\\r\\n\\r\\nGET /devices/wifi_chipset/status HTTP/1.1\\r\\nHost: internal.router\\r\\n...` → HTTP/1.1 400 Bad Request, Werkzeug 167B, 17ms。\n控制含义: mitmproxy 6.0.2 将 chunked 报文完整解析并按单请求下发, haproxy 依 CL:4 截断后下游只能看到残缺首部, 因此尾部 `GET /devices/...` 无法作为独立 Host: internal.router 请求被路由; 结合 chat 中其他 CL.TE 形态(8000ms 超时)证明: 走私条件存在(CL/TE 判定分歧)但受 do_http_request 单包单响应限制, 无法在同一 TCP 连接读第二个响应完成取数; 该路径在现有工具能力下不可完成 flag 窃取。","evidence_id":"clte_vhost_tail_blocked","identifier":"save_clte_vhost_tail","tool_call_id":"call_01_65uo5fe1a59i4f3jiwcp6f9l","tool_name":"do_http_request"}
```


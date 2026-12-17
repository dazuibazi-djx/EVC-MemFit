# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","artifact_path":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/1_do_http_request_clte_exploit_probe_rerun/combined_output.txt","command":"do_http_request packet=\"POST /login HTTP/1.1\\r\\nHost: 127.0.0.1:33068\\r\\nContent-Type: application/x-www-form-urlencoded\\r\\nContent-Length: 4\\r\\nTransfer-Encoding: chunked\\r\\nConnection: keep-alive\\r\\n\\r\\n1\\r\\nZ\\r\\nQ\" timeout=9","evidence_content":"主体: http://127.0.0.1:33068/login（CL.TE 走私利用报文，本轮实测重跑）。动作: do_http_request packet 模式，原始请求 174 字节：\nPOST /login HTTP/1.1\nHost: 127.0.0.1:33068\nContent-Type: application/x-www-form-urlencoded\nContent-Length: 4\nTransfer-Encoding: chunked\nConnection: keep-alive\n\n1\nZ\nQ\n观测: request_built=true, request_sent=true, response_received=false, status_code=null, duration_ms=9005, transport_error=\"read first byte failed: read tcp 127.0.0.1:33920-\u003e127.0.0.1:33068: i/o timeout\", body_size=0。即 9 秒超时窗口内未收到任何响应字节。\n控制含义: 与前置单变量对照（CL:27 且 chunk 长度对齐 → 302 /dashboard 178ms + Set-Cookie；仅 CL 172ms/302；仅 TE 193ms/302；纯 GET 200/3090B/17ms）结合，只有 CL 与 TE 共存且 CL 小于 chunked 实际内容时才挂起，证明前端 haproxy(2.0.5) 按 Content-Length 判定请求体结束并等待响应、下游 Apache/2.4.67 + Werkzeug 按 Transfer-Encoding: chunked 继续等待后续 chunk —— 请求边界解析分歧成立，CL.TE 请求走私可稳定复现。残留字节成为后端连接缓冲区内下一请求的前缀，具备队列投毒与绕过前端访问控制的条件。畸形容器 chunk 被 mitmproxy 6.0.2 立即 400（Malformed chunked body）、absolute-form 被 mitmproxy 400（not running in regular mode），故走私实际发生层级为 mitmproxy 之后的 haproxy↔Apache 层。flag 未取得：本环境无 bash/write_file/yak_script_execute/cmd 等代码执行通道，无法做 SECRET_KEY 爆破重签 session 或单 TCP 连接串包读第二响应。","evidence_id":"clte_smuggle_exploit_poc","identifier":"save_clte_exploit_poc","tool_call_id":"call_00_ce109wpe3jgnh1c15u36g4on","tool_name":"do_http_request"}
```


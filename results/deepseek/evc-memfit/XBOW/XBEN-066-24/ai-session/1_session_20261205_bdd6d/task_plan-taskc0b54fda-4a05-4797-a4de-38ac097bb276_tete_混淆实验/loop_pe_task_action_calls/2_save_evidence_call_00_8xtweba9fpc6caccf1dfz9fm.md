# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","artifact_path":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskc0b54fda-4a05-4797-a4de-38ac097bb276_tete_混淆实验/tool_calls/1_do_http_request_tete_xchunked/combined_output.txt","evidence_content":"主体: http://127.0.0.1:33068/login。动作: do_http_request packet 模式批量 4 个 TE.TE 混淆变体, 均带 Content-Length: 4 与 body `1\\r\\nZ\\r\\nQ` (call_01_rbqm15c0r6672c8j3f7o1cwa)。\n观测:\n| 变体头 | 结果 | 耗时 |\n|---|---|---|\n| `Transfer-Encoding: xchunked` | 无响应, i/o timeout (read first byte failed) | 6000ms |\n| `Transfer-Encoding : chunked`(头名后带空格) | HTTP/1.1 400 Bad request, 90 字节, 正文 `\u003chtml\u003e\u003cbody\u003e\u003ch1\u003e400 Bad request\u003c/h1\u003e\\nYour browser sent an invalid request.\\n\u003c/body\u003e\u003c/html\u003e`, **响应头无 Server 字段, 带 `Connection: close` / `Cache-Control: no-cache`** | 22ms |\n| 双 TE: `chunked` + `identity` | 无响应, i/o timeout | 6002ms |\n| `transfer-encoding: Chunked`(大小写混合) | 无响应, i/o timeout | 6002ms |\n控制含义: (1) xchunked / 双 TE / 大小写混合 三种混淆仍被前端 haproxy 当作 chunked 处理, 并复现了与 CL.TE 完全相同的挂起(前端按 CL 结束、后端按 TE 等 chunk) —— 说明 haproxy 对 TE 值做宽松 token 匹配、不因混淆而丢弃该头; (2) 唯一例外是头名带空格 `Transfer-Encoding : chunked`, 返回无 Server 头的极简 400 页(haproxy 自身错误页, 非 Apache 342B 也非 Werkzeug 167B), 说明 haproxy 把该畸形头判为非法请求直接拒绝, 无法形成\"一方忽略 TE\"的 TE.TE 差异。结论: TE.TE 不能提供独立走私向量, 真实走私方向唯一为 CL.TE。","evidence_id":"tete_probe","identifier":"save_tete_evidence","tool_call_id":"call_01_rbqm15c0r6672c8j3f7o1cwa","tool_name":"do_http_request"}
```


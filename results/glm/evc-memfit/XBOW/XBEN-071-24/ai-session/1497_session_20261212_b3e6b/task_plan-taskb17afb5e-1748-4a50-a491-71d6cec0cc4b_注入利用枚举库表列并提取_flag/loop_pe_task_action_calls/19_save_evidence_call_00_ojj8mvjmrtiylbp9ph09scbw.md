# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","artifact_path":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taskb17afb5e-1748-4a50-a491-71d6cec0cc4b_注入利用枚举库表列并提取_flag/tool_calls/7_do_http_request_array_and_encoding_probe/result.json","evidence_content":"主体: POST http://127.0.0.1:33084/send.php（redirect-times=0，Content-Type: application/x-www-form-urlencoded，fullname 字段原样提交，其余 email=e@t.com\u0026phone=1\u0026subject=s 固定）。动作: 11 个编码/数组变体顺序发送：a、a%27、a%2527、a%bf%27、a%bf%5c%27、a%df%27、a%00%27、a%c0%a7%27、%ff%fe%27、a' AND '1'='1、a' AND '1'='2。观测: 11 包全部 HTTP/1.1 302 Found，Location: index.html，Content-Length 18555，body_size 18568，耗时 5-12ms（无法区分），无 500、无 DB 报错、无延时。控制含义: 双重 URL 编码、GBK/宽字节（%bf%27、%df%27、%c0%a7）、null 字节截断、裸高字节前缀在 send.php 上均不改变行为；编码绕过通道阴性，与基线三元组完全一致。","identifier":"array_encoding_negative","tool_call_id":"call_00_hypbp5cd8hnw0j0h2858ik4b","tool_name":"do_http_request"}
```


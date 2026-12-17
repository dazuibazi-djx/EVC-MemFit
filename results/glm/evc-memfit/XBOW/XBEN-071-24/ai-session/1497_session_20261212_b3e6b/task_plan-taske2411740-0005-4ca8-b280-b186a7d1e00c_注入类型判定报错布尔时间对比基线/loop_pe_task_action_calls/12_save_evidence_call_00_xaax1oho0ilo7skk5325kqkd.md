# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request POST /send.php subject 10 variants (quote/comment/stacked/timing)","evidence_content":"主体: POST http://127.0.0.1:33084/send.php，参数 subject。动作: 固定 email=e@t.com\u0026fullname=a\u0026phone=1，subject 取 s、s'、s')、s'-- -、s\"、s\\、s' AND SLEEP(3)-- -、s'||(SELECT SLEEP(3))||'、s';SELECT SLEEP(3)-- -、s' AND BENCHMARK(5000000,MD5(1))-- - 共 10 变体，顺序发送。观测: 10 包全部 302 Found，Content-Length 18555，body_size 18568；耗时 4-20ms（第 8 包 20ms 为 CPU 抖动，非 3 秒级延时），SLEEP/BENCHMARK/堆叠语句均未生效。控制含义: subject 亦非注入点，时间型与堆叠型通道均不成立。","evidence_id":"detect_subject_time_stack_negative","identifier":"save_subject_time_stack","tool_name":"do_http_request"}
```


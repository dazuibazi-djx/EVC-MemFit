# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request POST /send.php phone 10 variants incl boolean/time","evidence_content":"主体: POST http://127.0.0.1:33084/send.php，参数 phone。动作: 固定 email=e@t.com\u0026fullname=a\u0026subject=s，phone 取 1、1'、1')、1'-- -、1\"、1\\、1 AND 1=1、1 AND 1=2、1' AND SLEEP(3)-- -、1'||(SELECT SLEEP(3))||' 共 10 变体，顺序发送。观测: 10 包全部 302 Found，Content-Length 18555，body_size 18568，耗时 4-12ms；数值型 AND 真/假对与 SLEEP(3) 均无差异。控制含义: phone 非注入点；至此 send.php 四字段在 form-urlencoded 下的报错/布尔/时间三类通道全部阴性（累计 47 个单变量载荷）。","evidence_id":"detect_phone_time_boolean_negative","identifier":"save_phone_time_boolean","tool_name":"do_http_request"}
```


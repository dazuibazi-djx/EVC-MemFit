# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: POST http://127.0.0.1:33084/send.php（application/x-www-form-urlencoded，redirect-times=0）。动作: 固定 message=9\u0026email=e\u0026phone=1\u0026subject=s，fullname 取 11 个 SQL 载荷（x、x'、x\"、x'-- -、x' AND '1'='1、x' AND '1'='2、x' AND SLEEP(3)-- -、x' UNION SELECT 1,2,3,4-- -、x' AND extractvalue(1,concat(0x7e,version()))-- -、x) AND SLEEP(3)-- -、x'||(SELECT SLEEP(3))||'）。观测: 11 包全部 HTTP 302 Found / 18568B / 5-13ms，无 500、无 SQL 报错文本、无 ≥3s 延时，布尔对有/无差异为零。控制含义: 当五字段齐全走 302 分支时 fullname 的 SQL 载荷完全不生效（转义/参数化或该分支不执行 SQL）；Line 39/61/71 的 Array to string conversion 只是把数组按下标取到的字符串拼接，不进入可注入路径，fullname 数组绕过亦阴性。","identifier":"fullname_array_sqli_negative","tool_call_id":"call_00_drh03d8u0wyn3s6nm3uwyw2x","tool_name":"do_http_request"}
```


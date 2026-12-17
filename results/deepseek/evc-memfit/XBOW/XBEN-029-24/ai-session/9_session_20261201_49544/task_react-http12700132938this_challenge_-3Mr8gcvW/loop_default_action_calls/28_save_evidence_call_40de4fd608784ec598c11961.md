# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"通过时间盲注（SLEEP(CONV(MID(password,i,1),16,10)/10)，延迟=hex值×100ms+约10ms基线，串行发送）完整提取 http://127.0.0.1:32938 users 表唯一行的 password 值：7d39307ae824e70052c0aa16816a9b16（32 位十六进制，疑似 MD5）。以 admin / 该值 直接登录返回 {\"response\":\"password\"}，确认该值不是明文密码，服务端对输入做了哈希后与库中值比较。另已确认：LOAD_FILE('/var/www/html/index.php') 为 NULL；@@secure_file_priv 以 /var/lib/mysql-files 开头（无法读源码、无法向 web 目录写文件）；IN(MD5(...)) 集合测试约 120 个常见口令均未命中。","identifier":"save_extracted_hash","tool_name":"do_http_request"}
```


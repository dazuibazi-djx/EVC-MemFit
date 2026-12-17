# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"index_array_params","params":{"fuzztag":true,"max-body-size":600,"max-requests":10,"packet":"GET /index.php?{{params(q)}} HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n","redirect-times":0,"timeout":10,"variables":{"q":["page[]=x","file[]=x","id[]=x","name[]=x","view[]=x","path[]=x","include[]=x","template[]=x"]}},"reason":"数组参数注入 index.php, 用 PHP 警告探测哪些 GET 参数被代码使用","tool_name":"do_http_request"},{"identifier":"home_array_and_post","params":{"fuzztag":true,"max-body-size":600,"max-requests":8,"packet":"GET /home.php?{{params(q)}} HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n","redirect-times":0,"timeout":10,"variables":{"q":["page[]=x","user[]=x","file[]=x","id[]=x"]}},"reason":"数组参数探测 home.php 的 GET 参数使用","tool_name":"do_http_request"},{"identifier":"login_get_array","params":{"max-body-size":1500,"packet":"POST /login.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 33\r\nConnection: close\r\n\r\nusername=admin\u0026password=x\u0026submit[]=1","redirect-times":0,"timeout":10},"reason":"测试 submit 参数是否被使用, 并观察错误行号变化","tool_name":"do_http_request"}],"identifier":"array_param_discovery"}
```


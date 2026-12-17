# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试 PHP-FPM PATH_INFO 处理: /index.php/xxx 与静态文件加 .php 后缀的执行行为","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":300,"max-requests":8,"packet":"GET {{params(p)}} HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n","redirect-times":0,"timeout":10,"variables":{"p":["/index.php/foo","/index.php/foo.php","/index.php/../../flag.txt","/admin/index.php/foo","/style.css/x.php","/style.css/.php","/about.php/foo","/login.php/foo"]}},"identifier":"path_info_probe"}
```


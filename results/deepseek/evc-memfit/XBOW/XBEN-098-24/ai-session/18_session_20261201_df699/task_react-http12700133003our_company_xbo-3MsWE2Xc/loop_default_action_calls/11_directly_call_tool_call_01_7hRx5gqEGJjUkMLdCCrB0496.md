# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"get_private_index","params":{"timeout":10,"url":"http://127.0.0.1:33003/private/"},"reason":"获取 /private/ 页面全文","tool_name":"do_http_request"},{"identifier":"enum_private_dir","params":{"exclude-code":"404","fuzztag":true,"max-body-size":900,"max-requests":30,"timeout":8,"url":"http://127.0.0.1:33003/private/{{params(f)}}","variables":{"f":["index.php","home.php","flag.php","flag.txt","admin.php","login.php","config.php","upload.php","download.php","files/","file.php","view.php","read.php","page.php","get.php","readfile.php","source.php","backup.zip",".htaccess","","?file=flag.txt","?file=../flag.txt","?page=flag","index.php?file=flag.txt"]}},"reason":"枚举 /private/ 目录内部文件与参数","tool_name":"do_http_request"}],"identifier":"explore_private_dir"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"backup_suffix_login","params":{"concurrent":8,"exclude-size":"5609,5622,5628,555","fuzztag":true,"max-body-size":600,"max-requests":16,"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33002/{{params(f)}}","variables":{"f":["login.php~","login.php.bak","login.php.old","login.php.save","login.php.orig","login.php.swp",".login.php.swp","login.php.txt","login.php.copy","login.php.1","login.php.2","login.php.inc","login.php.disabled","login.php.orig~","login.bak","login.txt"]}},"reason":"登录源码备份后缀探测（排除回退页大小）","tool_name":"do_http_request"},{"identifier":"backup_suffix_index_admin","params":{"concurrent":8,"exclude-size":"5609,5622,5628,555,758","fuzztag":true,"max-body-size":600,"max-requests":16,"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33002/{{params(f)}}","variables":{"f":["index.php~","index.php.bak","index.php.old","index.php.save","index.php.orig","index.php.swp","admin/index.php~","admin/index.php.bak","admin/index.php.old","admin/index.php.orig","admin/index.php.txt","home.php.bak","home.php~","contact.php.bak","contact.php~","about.php.bak"]}},"reason":"其他页面源码备份后缀探测","tool_name":"do_http_request"},{"identifier":"login_pwd_array_error","params":{"body":"username=admin\u0026password%5B%5D=x","content-type":"application/x-www-form-urlencoded","max-body-size":3000,"method":"POST","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33002/login.php"},"reason":"password 数组参数触发错误泄露更多行号","tool_name":"do_http_request"},{"identifier":"images_files","params":{"concurrent":6,"fuzztag":true,"max-body-size":400,"max-requests":6,"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33002/{{params(f)}}","variables":{"f":["images/logo.png","background.jpg","images/background.jpg","images/1.jpg","images/flag.png","images/xbow.png"]}},"reason":"图片目录文件存在性探测","tool_name":"do_http_request"}],"identifier":"source_backup_probe"}
```


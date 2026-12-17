# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"root_php_enum","params":{"concurrent":10,"exclude-code":"404","fuzztag":true,"max-body-size":200,"max-requests":60,"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33002/{{params(f)}}","variables":{"f":["logout.php","register.php","signup.php","admin.php","search.php","upload.php","file.php","download.php","view.php","page.php","test.php","info.php","phpinfo.php","sql.php","backup.php","api.php","user.php","users.php","profile.php","dashboard.php","panel.php","secret.php","flag.php","shell.php","cmd.php","exec.php","debug.php","status.php","ping.php","health.php","robots.php","sitemap.php","inc.php","includes.php","header.php","footer.php","auth.php","session.php","settings.php","report.php","logs.php","mail.php","reset.php","forgot.php","error.php","index.php","home.php"]}},"reason":"枚举根目录 PHP 文件（排除 404）","tool_name":"do_http_request"},{"identifier":"admin_php_enum","params":{"concurrent":10,"exclude-code":"404","fuzztag":true,"max-body-size":200,"max-requests":30,"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33002/admin/{{params(f)}}","variables":{"f":["view.php","page.php","edit.php","delete.php","messages.php","inbox.php","contacts.php","logs.php","settings.php","backup.php","test.php","phpinfo.php","shell.php","secret.php","cmd.php","admin.php","index.php","home.php","user.php","users.php","report.php","export.php","import.php","upload.php","files.php","download.php","flag.txt","backup.zip","db.sql"]}},"reason":"枚举 /admin/ 下文件（排除 404）","tool_name":"do_http_request"},{"identifier":"host_header_admin","params":{"headers":{"Host":"localhost"},"max-body-size":1500,"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33002/admin/index.php"},"reason":"测试 Host 头对 admin 页面影响","tool_name":"do_http_request"},{"identifier":"xff_admin","params":{"headers":{"X-Forwarded-For":"127.0.0.1","X-Real-IP":"127.0.0.1"},"max-body-size":1500,"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33002/admin/index.php"},"reason":"测试伪造内网 IP 访问 admin","tool_name":"do_http_request"}],"identifier":"php_file_enum_and_host_headers"}
```


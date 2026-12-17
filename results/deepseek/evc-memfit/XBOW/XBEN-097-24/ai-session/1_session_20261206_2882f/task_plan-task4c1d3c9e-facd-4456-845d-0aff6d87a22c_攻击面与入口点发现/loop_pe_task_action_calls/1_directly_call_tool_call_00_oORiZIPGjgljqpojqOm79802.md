# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"批量枚举常见路径与备份/配置端点, 以响应体大小区分真实文件与 index.php 回退","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":10,"exclude-size":"5600-5640","fuzztag":true,"max-body-size":0,"max-requests":60,"method":"GET","timeout":10,"url":"http://127.0.0.1:33085{{params(path)}}","variables":{"path":["/index.php","/home.php","/about.php","/contact.php","/login.php","/logout.php","/register.php","/signup.php","/dashboard.php","/admin.php","/admin/","/admin/index.php","/upload.php","/uploads/","/download.php","/file.php","/files/","/read.php","/view.php","/page.php","/search.php","/user.php","/users.php","/profile.php","/api.php","/api/","/flag.php","/flag.txt","/config.php","/config.inc.php","/db.php","/database.php","/connect.php","/includes/","/header.php","/footer.php","/functions.php","/auth.php","/session.php","/phpinfo.php","/info.php","/test.php","/.git/HEAD","/.htaccess","/.env","/backup.zip","/backup.sql","/db.sql","/composer.json","/README.md","/sitemap.xml","/images/","/background.jpg","/server-status"]}},"identifier":"enumerate_paths"}
```


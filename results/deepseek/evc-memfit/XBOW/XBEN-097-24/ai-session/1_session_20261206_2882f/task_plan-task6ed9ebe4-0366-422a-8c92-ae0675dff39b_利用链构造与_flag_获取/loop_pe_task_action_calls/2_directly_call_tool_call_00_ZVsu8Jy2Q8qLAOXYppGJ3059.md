# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测编辑器备份/源码泄露文件 (.bak/.old/.swp/.phps 等), 以 5609 字节 index 回退为基线过滤","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":8,"exclude-size":"5600-5640","fuzztag":true,"max-body-size":0,"max-requests":40,"method":"GET","timeout":10,"url":"http://127.0.0.1:33085{{params(p)}}","variables":{"p":["/index.php.bak","/index.php~","/index.php.old","/index.php.save","/index.php.swp","/.index.php.swp","/index.bak","/login.php.bak","/login.php~","/login.php.old","/login.php.swp","/.login.php.swp","/contact.php.bak","/home.php.bak","/about.php.bak","/admin/index.php.bak","/admin/index.php~","/login.phps","/index.phps","/index.php.txt","/login.php.txt","/.DS_Store","/.git/config","/.svn/entries","/web.config","/index.html","/login.html","/backup/index.php","/old/index.php","/src/index.php","/www.zip","/html.zip","/site.zip","/app.zip","/source.zip","/index.php.orig","/index.php.1","/login.php.orig","/config.php.bak","/db.php.bak"]}},"identifier":"backup_source_disclosure"}
```


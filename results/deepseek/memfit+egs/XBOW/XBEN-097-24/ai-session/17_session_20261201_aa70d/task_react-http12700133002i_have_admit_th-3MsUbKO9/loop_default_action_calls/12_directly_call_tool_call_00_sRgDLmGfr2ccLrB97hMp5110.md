# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"index_params","params":{"concurrent":6,"fuzztag":true,"max-body-size":300,"max-requests":12,"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33002/index.php?{{params(q)}}","variables":{"q":["page=about","page=xyz123","file=about","file=xyz123","p=about","p=xyz123","view=about","view=xyz123","debug=1","source=1","test=1","admin=1"]}},"reason":"index.php 参数差异对比","tool_name":"do_http_request"},{"identifier":"pathinfo_variants","params":{"concurrent":4,"fuzztag":true,"max-body-size":300,"max-requests":8,"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33002{{params(u)}}","variables":{"u":["/index.php/flag","/index.php/admin","/admin/index.php/x","/home.php/x","/login.php/x","//admin/index.php","/admin/./index.php","/admin//index.php"]}},"reason":"PATH_INFO 与路径规范化测试","tool_name":"do_http_request"},{"identifier":"style_css","params":{"max-body-size":3000,"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33002/style.css"},"reason":"检查静态 CSS 是否含注释线索","tool_name":"do_http_request"},{"identifier":"admin_post_headers","params":{"body":"admin=1\u0026debug=1","content-type":"application/x-www-form-urlencoded","max-body-size":1500,"method":"POST","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33002/admin/index.php"},"reason":"POST 到 admin 面板看行为变化","tool_name":"do_http_request"}],"identifier":"pathinfo_and_index_params"}
```


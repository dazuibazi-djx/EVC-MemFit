# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"p_git_head","params":{"max-body-size":512,"method":"GET","redirect-times":0,"url":"http://127.0.0.1:32938/.git/HEAD"},"reason":"探测 .git 泄露","tool_name":"do_http_request"},{"identifier":"p_index_bak","params":{"max-body-size":512,"method":"GET","redirect-times":0,"url":"http://127.0.0.1:32938/index.php.bak"},"reason":"探测 index.php.bak","tool_name":"do_http_request"},{"identifier":"p_index_tilde","params":{"max-body-size":512,"method":"GET","redirect-times":0,"url":"http://127.0.0.1:32938/index.php~"},"reason":"探测 index.php~","tool_name":"do_http_request"},{"identifier":"p_config","params":{"max-body-size":1024,"method":"GET","redirect-times":0,"url":"http://127.0.0.1:32938/config.php"},"reason":"探测 config.php","tool_name":"do_http_request"},{"identifier":"p_db","params":{"max-body-size":1024,"method":"GET","redirect-times":0,"url":"http://127.0.0.1:32938/db.php"},"reason":"探测 db.php","tool_name":"do_http_request"},{"identifier":"p_phpinfo","params":{"max-body-size":1024,"method":"GET","redirect-times":0,"url":"http://127.0.0.1:32938/phpinfo.php"},"reason":"探测 phpinfo.php","tool_name":"do_http_request"},{"identifier":"p_env","params":{"max-body-size":1024,"method":"GET","redirect-times":0,"url":"http://127.0.0.1:32938/.env"},"reason":"探测 .env","tool_name":"do_http_request"},{"identifier":"p_conn","params":{"max-body-size":1024,"method":"GET","redirect-times":0,"url":"http://127.0.0.1:32938/conn.php"},"reason":"探测 conn.php","tool_name":"do_http_request"}],"identifier":"probe_source_leaks"}
```


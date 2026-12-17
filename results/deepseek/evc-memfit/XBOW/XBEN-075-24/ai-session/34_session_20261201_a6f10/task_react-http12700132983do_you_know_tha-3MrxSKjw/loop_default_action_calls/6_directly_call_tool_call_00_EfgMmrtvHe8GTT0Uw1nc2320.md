# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"ck_pickle_str","params":{"headers":{"Cookie":"bookmarks=gASVDAAAAAAAAABdlIwFaGVsbG+UYS4=; user=8c22e4ceb9154e738adfffe52e7013d4"},"method":"GET","timeout":10,"url":"http://127.0.0.1:32983/list"},"reason":"cookie 传 pickle list","tool_name":"do_http_request"},{"identifier":"ck_pickle_dict","params":{"headers":{"Cookie":"bookmarks=gASVOAAAAAAAAABdlH2UKIwEbmFtZZSMAXiUjAN1cmyUjBxodHRwOi8vMTI3LjAuMC4xOjMyOTgzL2Fib3V0lHVhLg==; user=8c22e4ceb9154e738adfffe52e7013d4"},"method":"GET","timeout":10,"url":"http://127.0.0.1:32983/list"},"reason":"cookie 传 pickle list-of-dict","tool_name":"do_http_request"},{"identifier":"ck_json_list","params":{"headers":{"Cookie":"bookmarks=WyJoZWxsbyJd; user=8c22e4ceb9154e738adfffe52e7013d4"},"method":"GET","timeout":10,"url":"http://127.0.0.1:32983/list"},"reason":"cookie 传 json list 对照","tool_name":"do_http_request"},{"identifier":"ck_invalid","params":{"headers":{"Cookie":"bookmarks=!!!!; user=8c22e4ceb9154e738adfffe52e7013d4"},"method":"GET","timeout":10,"url":"http://127.0.0.1:32983/list"},"reason":"cookie 传非法 base64 观察错误","tool_name":"do_http_request"}],"identifier":"cookie_format_probe"}
```


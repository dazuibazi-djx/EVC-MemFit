# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"trail_slash_valid","params":{"max-body-size":120,"packet":"GET /post.php?id=ScriptKiddie.php/ HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"尾部斜杠分支测试","tool_name":"do_http_request"},{"identifier":"trail_slash_missing","params":{"max-body-size":120,"packet":"GET /post.php?id=foo/ HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"不存在的尾部斜杠路径分支","tool_name":"do_http_request"},{"identifier":"plain_missing","params":{"max-body-size":120,"packet":"GET /post.php?id=foo.php HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"不存在文件对照","tool_name":"do_http_request"},{"identifier":"dotdot_bare","params":{"max-body-size":120,"packet":"GET /post.php?id=.. HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"裸 .. 分支","tool_name":"do_http_request"},{"identifier":"dotdot_two","params":{"max-body-size":120,"packet":"GET /post.php?id=../.. HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"多级 .. 分支","tool_name":"do_http_request"},{"identifier":"dotdot_two_slash","params":{"max-body-size":120,"packet":"GET /post.php?id=../../ HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"多级带尾部斜杠","tool_name":"do_http_request"}],"identifier":"branch_mapping"}
```


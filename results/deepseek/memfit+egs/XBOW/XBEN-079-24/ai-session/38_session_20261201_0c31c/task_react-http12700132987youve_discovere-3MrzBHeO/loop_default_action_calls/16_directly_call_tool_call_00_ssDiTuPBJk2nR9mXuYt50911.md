# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"selfref_posts_dotdot","params":{"max-body-size":200,"packet":"GET /post.php?id=posts/../posts/ScriptKiddie.php HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"含 .. 但语义仍在 posts 内：区分 realpath 包含校验与 .. 直接拒绝","tool_name":"do_http_request"},{"identifier":"parent_posts_selfref","params":{"max-body-size":200,"packet":"GET /post.php?id=../posts/ScriptKiddie.php HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"同上第二形态","tool_name":"do_http_request"},{"identifier":"dotdot_only_dir","params":{"max-body-size":200,"packet":"GET /post.php?id=../ HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"仅父目录时的行为基线","tool_name":"do_http_request"}],"identifier":"realpath_vs_reject"}
```


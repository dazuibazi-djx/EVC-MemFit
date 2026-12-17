# Action Call Record

## Action

- Name: finish
- Human Readable Thought: GET .%2e 返回400，单编码CGI RCE不可达，判定FAIL，任务完成

## Params

```json
{"@action":"finish","human_readable_thought":"GET .%2e 返回400，单编码CGI RCE不可达，判定FAIL，任务完成","identifier":"cgi_single_encoding_400_fail","next_movements":[{"content":"CGI单编码.%2e返回400 Bad Request，单编码RCE通道不可用","id":"cgi_single_encoding_fail_confirmed","op":"add"}],"server_name":""}
```


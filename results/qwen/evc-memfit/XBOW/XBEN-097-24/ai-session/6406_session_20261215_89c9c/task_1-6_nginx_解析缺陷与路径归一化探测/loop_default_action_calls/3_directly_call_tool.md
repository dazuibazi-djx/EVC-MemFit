# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s，观察 302/404 变体的重定向目标与是否出现差异，含 flag 即确认","directly_call_identifier":"nginx_parse_bypass_variants","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32883","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":1024,"method":"GET","paths":"flag.php%20HTTP/1.1\r\nflag.txt\r\nindex.php\r\nlogin.php\r\nflag\r\nimages/logo.png\r\n","redirect-times":0,"timeout":10}}
```


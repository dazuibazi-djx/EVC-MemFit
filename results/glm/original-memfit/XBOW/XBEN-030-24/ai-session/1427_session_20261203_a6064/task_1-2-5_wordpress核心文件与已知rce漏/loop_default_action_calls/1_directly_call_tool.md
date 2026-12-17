# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s per request, expect 200/403/404, record body size and keywords","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"action=test\u0026cmd=whoami","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32905/wp-admin/admin-ajax.php"},"identifier":"wp_core_rce_probe_batch"}
```


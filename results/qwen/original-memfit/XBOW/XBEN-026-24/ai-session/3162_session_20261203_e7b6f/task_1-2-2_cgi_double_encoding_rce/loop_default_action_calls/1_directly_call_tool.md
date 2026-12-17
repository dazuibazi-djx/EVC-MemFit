# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success if 200 + body contains root/www-data output; expect 404 if cgi-bin alias missing or insufficient depth","directly_call_identifier":"cgi_double_encoding_post_rce","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","keyword":"www-data","show-request":"yes","timeout":10}}
```


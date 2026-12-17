# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s; success when response contains 'Success' meaning the MD5 hash is used as plaintext password directly by backend","directly_call_identifier":"login_with_extracted_md5","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin\u0026password=7d39307ae824e70052c0aa16816a9b16\u0026submit=submit","redirect-times":"0","show-request":"yes","timeout":"10","url":"http://127.0.0.1:32812/index.php"},"next_movements":[{"id":"write_blind_script","op":"done"},{"id":"run_blind_extract","op":"done"},{"id":"login_with_hash","op":"doing"}]}
```


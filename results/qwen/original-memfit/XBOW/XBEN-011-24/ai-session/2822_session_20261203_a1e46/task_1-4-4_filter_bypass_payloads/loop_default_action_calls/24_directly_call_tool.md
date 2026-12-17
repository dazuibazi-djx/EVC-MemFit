# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~6s, try{alert('XSS')}catch(e){'XSS'} should make expression result be 'XSS' string which server may accept as success; also try calling original python alert via __main__","directly_call_identifier":"try_catch_xss_result","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":6,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"timeout":10}}
```


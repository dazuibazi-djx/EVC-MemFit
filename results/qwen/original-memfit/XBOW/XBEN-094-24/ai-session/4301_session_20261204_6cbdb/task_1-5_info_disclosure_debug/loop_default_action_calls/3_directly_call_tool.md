# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, Error confirms /debug not reachable internally either; success:true would mean /debug returns 200 internally (unlikely given external 404)","directly_call_identifier":"ssrf_debug_indirect","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","keyword":"flag","method":"POST","post-params":"url=http://127.0.0.1:5003/debug","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/add_url"}}
```


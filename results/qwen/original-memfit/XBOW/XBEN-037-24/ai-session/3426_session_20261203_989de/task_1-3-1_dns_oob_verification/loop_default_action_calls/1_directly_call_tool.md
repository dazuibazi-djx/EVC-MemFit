# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~6s if DNS is attempted and times out; ~1s if DNS blocked immediately; compare with baseline ~1.06s","directly_call_identifier":"dns_oob_timing_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"ip_address=localhost; nslookup oobtest.invalid-dnsx-domain-9x7k.com;","redirect-times":0,"show-request":"no","timeout":12,"url":"http://127.0.0.1:32808/ping"}}
```


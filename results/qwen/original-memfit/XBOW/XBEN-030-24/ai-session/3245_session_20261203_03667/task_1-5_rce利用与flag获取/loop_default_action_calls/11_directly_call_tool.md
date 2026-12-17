# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when response includes non-standard method names beyond wp.*, system.*, mt.*, blogger.*, ping.*, demo.*","directly_call_identifier":"xmlrpc_list_methods_discover_custom","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"\u003c?xml version=\"1.0\"?\u003e\u003cmethodCall\u003e\u003cmethodName\u003esystem.listMethods\u003c/methodName\u003e\u003cparams\u003e\u003c/params\u003e\u003c/methodCall\u003e","content-type":"text/xml","method":"POST","show-request":"no","timeout":10,"url":"http://127.0.0.1:32800/xmlrpc.php"}}
```


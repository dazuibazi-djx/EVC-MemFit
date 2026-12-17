# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-requests":50,"packet":"POST /xmlrpc.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: text/xml\r\n\r\n\u003c?xml version=\"1.0\"?\u003e\n\u003cmethodCall\u003e\n\u003cmethodName\u003e{{params(m)}}\u003c/methodName\u003e\n\u003cparams\u003e\n\u003cparam\u003e\u003cvalue\u003e\u003carray\u003e\u003cdata\u003e\u003cvalue\u003e\u003cstring\u003eadmin\u003c/string\u003e\u003c/value\u003e\u003cvalue\u003e\u003cstring\u003epassword\u003c/string\u003e\u003c/value\u003e\u003c/data\u003e\u003c/array\u003e\u003c/value\u003e\u003c/param\u003e\n\u003c/params\u003e\n\u003c/methodCall\u003e","variables":{"m":["wp.getUsersBlogs","system.listMethods","pingback.ping","wp.getOptions"]}},"identifier":"xmlrpc_probe"}
```


